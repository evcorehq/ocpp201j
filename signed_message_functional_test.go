//go:build !unit && !integration

package ocpp201j_test

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/ocpp201j"
)

const (
	// rsaBits is the RSA key size that RFC 7518 requires at least.
	rsaBits = 2048
	// smallRSABits is an RSA key size below that minimum.
	smallRSABits = 1024
	// rsaExponent is the usual RSA public exponent, F4.
	rsaExponent = 65537
	// Fields and sections of the signed messages.
	fieldAlgorithm     = "alg"
	fieldHash          = "x5t#S256"
	fieldSigned        = "SignedPayload"
	fieldProtected     = "SignedPayload.protected"
	fieldSignedPayload = "SignedPayload.payload"
	fieldSignature     = "SignedPayload.signature"
	section71          = "7.1"
	section72          = "7.2"
	section73          = "7.3"
	section74          = "7.4"
	// signedBoot is the Action of a signed BootNotification.
	signedBoot = ocpp201j.Action("BootNotification-Signed")
	// esAlgorithm is the "alg" of ES256.
	esAlgorithm = ocpp201j.SignatureAlgorithmES256
	// goodHeader is a JWS Protected Header of a signed BootNotification
	// CALL.
	headerStart = `{"alg":"ES256","OCPPAction":"BootNotification",`
	goodHeader  = headerStart + `"OCPPMessageTypedId":2}`
	// protectedStart starts a <SignedPayload> with its "protected" member.
	protectedStart = `{"protected":"`
	// serialNumber is the serial number of the test certificates.
	serialNumber = 1
)

// testKeys holds the keys of the tests, made once.
type testKeys struct {
	ec256, ec384 *ecdsa.PrivateKey
	rsa          *rsa.PrivateKey
	smallRSA     publicKeySigner
}

// keys returns the keys of the tests. It makes them once, because RSA
// keys are slow to make.
//
//nolint:gochecknoglobals // A cache of test keys.
var keys = sync.OnceValue(func() testKeys {
	ec256, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ec384, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	rsaKey, _ := rsa.GenerateKey(rand.Reader, rsaBits)

	return testKeys{
		ec256: ec256, ec384: ec384, rsa: rsaKey, smallRSA: smallRSAKey(),
	}
})

// emptyECKey returns a P-256 key with no number and no point.
func emptyECKey() *ecdsa.PrivateKey {
	key := new(ecdsa.PrivateKey)
	key.Curve = elliptic.P256()

	return key
}

// smallRSAKey returns a signer whose public key is an RSA key of 1024
// bits, below the minimum of RFC 7518, section 3.3. Sign and Verify reject
// it before they use it, so it needs no private key.
func smallRSAKey() publicKeySigner {
	const (
		// topBit and lowBit make an odd number of smallRSABits bits.
		topBit = smallRSABits - 1
		lowBit = 0
		set    = 1
	)

	modulus := new(big.Int).SetBit(new(big.Int), topBit, set)
	modulus.SetBit(modulus, lowBit, set)

	return publicKeySigner{
		public: &rsa.PublicKey{N: modulus, E: rsaExponent},
	}
}

// publicKeySigner is a crypto.Signer that has only a public key. Its Sign
// always fails.
type publicKeySigner struct {
	public *rsa.PublicKey
}

func (s publicKeySigner) Public() crypto.PublicKey {
	return s.public
}

func (publicKeySigner) Sign(
	io.Reader, []byte, crypto.SignerOpts,
) ([]byte, error) {
	return nil, io.ErrUnexpectedEOF
}

// encode returns text in base64url with no padding.
func encode(text string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(text))
}

// bootCall returns the BootNotification CALL of section 4.2.1.
func bootCall(t *testing.T) ocpp201j.Call {
	t.Helper()

	return callOf(t, ocpp201j.ActionBootNotification, fnBootPayload)
}

// callOf returns a CALL with the sample message ID.
func callOf(
	t *testing.T,
	action ocpp201j.Action,
	payload string,
) ocpp201j.Call {
	t.Helper()

	call, err := ocpp201j.NewCall(
		fnMustMessageId(t, fnSampleId), action, json.RawMessage(payload),
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return call
}

// signedCall returns a CALL with the Action signedBoot and payload.
func signedCall(t *testing.T, payload string) ocpp201j.Call {
	t.Helper()

	call, err := ocpp201j.NewCall(
		fnMustMessageId(t, fnSampleId), signedBoot, json.RawMessage(payload),
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return call
}

// selfSigned returns a self-signed certificate of key.
func selfSigned(t *testing.T, key crypto.Signer) *x509.Certificate {
	t.Helper()

	template := new(x509.Certificate)
	template.SerialNumber = big.NewInt(serialNumber)
	template.Subject.CommonName = "CSMS"
	template.NotBefore = time.Now()
	template.NotAfter = time.Now().Add(time.Hour)

	der, err := x509.CreateCertificate(
		rand.Reader, template, template, key.Public(), key,
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return certificate
}

// mustSign returns call signed with key, or fails the test.
func mustSign(
	t *testing.T,
	call ocpp201j.Call,
	algorithm ocpp201j.SignatureAlgorithm,
	key crypto.Signer,
) ocpp201j.Call {
	t.Helper()

	signed, err := ocpp201j.Sign(call, algorithm, key, nil)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return signed
}

// checkSignatureError fails the test unless err is a *ValidationError for
// field and section that wraps sentinel.
func checkSignatureError(
	t *testing.T,
	err, sentinel error,
	field, section string,
) {
	t.Helper()

	if !errors.Is(err, sentinel) {
		t.Fatalf("expected %v, got %v", sentinel, err)
	}

	validationErr := fnValidationError(t, err)
	if validationErr.Field != field || validationErr.Section != section {
		t.Fatalf(
			"got field %q section %q, want %q %q",
			validationErr.Field, validationErr.Section, field, section,
		)
	}
}

func TestSign_roundTrip(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		algorithm ocpp201j.SignatureAlgorithm
		key       crypto.Signer
	}{
		{ocpp201j.SignatureAlgorithmES256, keys().ec256},
		{ocpp201j.SignatureAlgorithmRS256, keys().rsa},
		{ocpp201j.SignatureAlgorithmRS384, keys().rsa},
	} {
		t.Run(test.algorithm.String(), func(t *testing.T) {
			t.Parallel()
			checkSignRoundTrip(t, test.algorithm, test.key)
		})
	}
}

// checkSignRoundTrip signs the BootNotification CALL with key and a
// certificate, and checks the signed message.
func checkSignRoundTrip(
	t *testing.T,
	algorithm ocpp201j.SignatureAlgorithm,
	key crypto.Signer,
) {
	t.Helper()

	certificate := selfSigned(t, key)

	signed, err := ocpp201j.Sign(bootCall(t), algorithm, key, certificate)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	checkSigned(t, signed, algorithm, key.Public())

	_, signature, _ := ocpp201j.ExtractSigned(signed)
	hash := sha256.Sum256(certificate.Raw)

	if !bytes.Equal(signature.CertificateHash(), hash[:]) {
		t.Fatalf(fnErrFmtGotWant, signature.CertificateHash(), hash)
	}
}

// checkSigned checks that signed is the signed BootNotification CALL and
// that its signature validates with key.
func checkSigned(
	t *testing.T,
	signed ocpp201j.Call,
	algorithm ocpp201j.SignatureAlgorithm,
	key crypto.PublicKey,
) {
	t.Helper()

	if signed.Action() != signedBoot ||
		signed.MessageId().String() != fnSampleId {
		t.Fatalf(fnErrFmtGotWant, signed.Action(), signedBoot)
	}

	normal, signature, err := ocpp201j.ExtractSigned(signed)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	if fnMustMarshal(t, normal) != fnMustMarshal(t, bootCall(t)) {
		t.Fatalf(fnErrFmtGotWant, fnMustMarshal(t, normal), fnBootPayload)
	}

	if signature.Algorithm() != algorithm {
		t.Fatalf(fnErrFmtGotWant, signature.Algorithm(), algorithm)
	}

	err = signature.Verify(key)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}
}

// failingSigner is a crypto.Signer whose Sign returns signature and err.
type failingSigner struct {
	key       crypto.Signer
	signature []byte
	err       error
}

func (s failingSigner) Public() crypto.PublicKey {
	return s.key.Public()
}

func (s failingSigner) Sign(
	io.Reader, []byte, crypto.SignerOpts,
) ([]byte, error) {
	return s.signature, s.err
}

func TestSign_errors(t *testing.T) {
	t.Parallel()

	for name, test := range signCases(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, signErr := ocpp201j.Sign(
				test.call, test.algorithm, test.key, test.certificate,
			)
			fnCheckFieldSection(t, signErr, test.field, test.section)
		})
	}
}

// signCase is a call of Sign that breaks a rule of section 7.
type signCase struct {
	call        ocpp201j.Call
	algorithm   ocpp201j.SignatureAlgorithm
	key         crypto.Signer
	certificate *x509.Certificate
	field       string
	section     string
}

// signCases returns the calls of Sign that fail, by name.
func signCases(t *testing.T) map[string]signCase {
	t.Helper()

	otherKey := selfSigned(t, keys().rsa)

	return map[string]signCase{
		"signed Action": {
			signedCall(t, fnEmptyObject), esAlgorithm, keys().ec256, nil,
			fnFieldAction, section71,
		},
		"unknown algorithm": {
			bootCall(t), "HS256", keys().ec256, nil, fieldAlgorithm, section73,
		},
		"nil key": {
			bootCall(t), esAlgorithm, nil, nil, fieldAlgorithm, section73,
		},
		"key that was not loaded": {
			bootCall(t), esAlgorithm, (*ecdsa.PrivateKey)(nil), nil,
			fieldAlgorithm, section73,
		},
		"EC key with no point": {
			bootCall(t), esAlgorithm, emptyECKey(), nil, fieldAlgorithm,
			section73,
		},
		"RSA key for ES256": {
			bootCall(t), esAlgorithm, keys().rsa, nil, fieldAlgorithm,
			section73,
		},
		"P-384 key for ES256": {
			bootCall(t), esAlgorithm, keys().ec384, nil, fieldAlgorithm,
			section73,
		},
		"EC key for RS256": {
			bootCall(t), ocpp201j.SignatureAlgorithmRS256, keys().ec256, nil,
			fieldAlgorithm, section73,
		},
		"small RSA key": {
			bootCall(t), ocpp201j.SignatureAlgorithmRS384, keys().smallRSA,
			nil, fieldAlgorithm, section73,
		},
		"certificate of another key": {
			bootCall(t), esAlgorithm, keys().ec256, otherKey, fieldHash,
			section74,
		},
	}
}

// Section 7.1 appends "-Signed" to the Action of a normal message.
func TestSign_noNormalAction(t *testing.T) {
	t.Parallel()

	var noAction ocpp201j.Call

	onlySuffix := callOf(t, "-Signed", fnEmptyObject)

	for _, call := range []ocpp201j.Call{noAction, onlySuffix} {
		_, err := ocpp201j.Sign(call, esAlgorithm, keys().ec256, nil)
		fnCheckFieldSection(t, err, fnFieldAction, section71)
	}
}

func TestSign_signerErrors(t *testing.T) {
	t.Parallel()

	_, err := ocpp201j.Sign(bootCall(t), esAlgorithm, failingSigner{
		key: keys().ec256, signature: nil, err: io.ErrUnexpectedEOF,
	}, nil)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf(fnErrFmtGotWant, err, io.ErrUnexpectedEOF)
	}

	_, err = ocpp201j.Sign(bootCall(t), esAlgorithm, failingSigner{
		key: keys().ec256, signature: []byte("x"), err: nil,
	}, nil)
	if err == nil {
		t.Fatal(fnErrNoError)
	}
}

// R and S of ES256 are 32 octets each (RFC 7518, section 3.4), and positive.
func TestSign_signerOutOfRange(t *testing.T) {
	t.Parallel()

	const (
		one   = 1
		minus = -1
		// limitBits is the size of R and S in bits.
		limitBits = 256
	)

	fits := big.NewInt(one)
	tooLarge := new(big.Int).Lsh(fits, limitBits)

	for name, parts := range map[string]struct{ R, S *big.Int }{
		"R too large": {R: tooLarge, S: fits},
		"S too large": {R: fits, S: tooLarge},
		"R zero":      {R: new(big.Int), S: fits},
		"S negative":  {R: fits, S: big.NewInt(minus)},
	} {
		signature, err := asn1.Marshal(parts)
		if err != nil {
			t.Fatalf(fnErrFmtUnexpected, err)
		}

		_, err = ocpp201j.Sign(bootCall(t), esAlgorithm, failingSigner{
			key: keys().ec256, signature: signature, err: nil,
		}, nil)
		if !errors.Is(err, ocpp201j.ErrInvalidSignature) {
			t.Errorf("%s: %v, want ErrInvalidSignature", name, err)
		}
	}
}

func TestExtractSigned_errors(t *testing.T) {
	t.Parallel()

	_, _, err := ocpp201j.ExtractSigned(bootCall(t))
	fnCheckFieldSection(t, err, fnFieldAction, section71)

	checkSignedTwice(t)

	for name, test := range extractCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, _, extractErr := ocpp201j.ExtractSigned(
				signedCall(t, test.payload),
			)
			fnCheckFieldSection(t, extractErr, test.field, test.section)
		})
	}
}

// checkSignedTwice checks that the Action before "-Signed" is the one of a
// normal message.
func checkSignedTwice(t *testing.T) {
	t.Helper()

	const suffix = "-Signed"

	for _, action := range []ocpp201j.Action{suffix, signedBoot} {
		payload := jws(`{"alg":"ES256","OCPPAction":"`+string(action)+
			`","OCPPMessageTypedId":2}`, fnEmptyObject)

		twice := callOf(t, action+suffix, payload)

		_, _, err := ocpp201j.ExtractSigned(twice)
		fnCheckFieldSection(t, err, fnFieldAction, section71)
	}
}

// extractCase is a <SignedPayload> that breaks a rule of section 7.
type extractCase struct {
	payload, field, section string
}

// jws returns a Flattened JWS JSON Serialization with header, payload and a
// signature.
func jws(header, payload string) string {
	return protectedStart + encode(header) + `","payload":"` +
		encode(payload) + `","signature":"c2ln"}`
}

// extractCases returns the <SignedPayload> values that ExtractSigned
// rejects, by name.
func extractCases() map[string]extractCase {
	cases := headerCases()
	maps.Copy(cases, unprotectedCases())
	maps.Copy(cases, map[string]extractCase{
		"null": {fnJSONNull, fieldSigned, section71},
		"signatures": {
			`{"signatures":[],"protected":"e30","payload":"e30",` +
				`"signature":""}`, fieldSigned, section71,
		},
		"no protected": {
			`{"payload":"e30","signature":""}`, fieldProtected, section71,
		},
		"protected number": {
			`{"protected":1,"payload":"e30","signature":""}`, fieldProtected,
			section71,
		},
		"protected padding": {
			`{"protected":"e30=","payload":"e30","signature":""}`,
			fieldProtected, section71,
		},
		"protected line break": {
			protectedStart + encode(goodHeader) + `\r\n","payload":"e30",` +
				`"signature":"c2ln"}`, fieldProtected, section71,
		},
		"payload line break": {
			protectedStart + encode(goodHeader) + `","payload":"e3\n0",` +
				`"signature":"c2ln"}`, fieldSignedPayload, section71,
		},
		"signature null": {
			protectedStart + encode(goodHeader) +
				`","payload":"e30","signature":null}`,
			fieldSignature, section71,
		},
		"signature line break": {
			protectedStart + encode(goodHeader) + `","payload":"e30",` +
				`"signature":"c2\nln"}`, fieldSignature, section71,
		},
		"header array": {jws(`[]`, fnEmptyObject), fieldProtected, section71},
		"header null": {
			jws(fnJSONNull, fnEmptyObject), fieldProtected, section71,
		},
		"crit": {
			jws(headerStart+
				`"OCPPMessageTypedId":2,"crit":["b64"]}`, fnEmptyObject),
			fieldProtected, section71,
		},
	})

	return cases
}

// withHeader returns a valid <SignedPayload> with the JWS Unprotected Header.
func withHeader(unprotected string) string {
	return strings.TrimSuffix(jws(goodHeader, fnEmptyObject), "}") +
		`,"header":` + unprotected + "}"
}

// unprotectedCases returns the <SignedPayload> values with a JWS Unprotected
// Header that ExtractSigned rejects, by name.
func unprotectedCases() map[string]extractCase {
	cases := make(map[string]extractCase)

	for name, unprotected := range map[string]string{
		"without object": fnJSONNull,
		"empty":          fnEmptyObject,
		"array":          `["kid"]`,
		"protected name": `{"alg":"none"}`,
		"crit":           `{"crit":["b64"]}`,
	} {
		cases["unprotected "+name] = extractCase{
			withHeader(unprotected), fieldSigned + ".header", section71,
		}
	}

	return cases
}

// headerCases returns the <SignedPayload> values with a JWS Protected Header
// that ExtractSigned rejects, by name.
func headerCases() map[string]extractCase {
	return map[string]extractCase{
		"other OCPPAction": {
			jws(`{"alg":"ES256","OCPPAction":"Heartbeat",`+
				`"OCPPMessageTypedId":2}`, fnEmptyObject), fieldProtected,
			section71,
		},
		"no OCPPMessageTypedId": {
			jws(`{"alg":"ES256","OCPPAction":"BootNotification"}`,
				fnEmptyObject), fieldProtected, section71,
		},
		"other message type": {
			jws(headerStart+
				`"OCPPMessageTypedId":6}`, fnEmptyObject), fieldProtected,
			section71,
		},
		"other MessageId": {
			jws(headerStart+
				`"OCPPMessageTypedId":"1"}`, fnEmptyObject), fieldProtected,
			section71,
		},
		"no alg": {
			jws(`{"OCPPAction":"BootNotification","OCPPMessageTypedId":2}`,
				fnEmptyObject), fieldAlgorithm, section73,
		},
		"alg none": {
			jws(`{"alg":"none","OCPPAction":"BootNotification",`+
				`"OCPPMessageTypedId":2}`, fnEmptyObject), fieldAlgorithm,
			section73,
		},
		"x5t#S256 number": {
			jws(headerStart+
				`"OCPPMessageTypedId":2,"x5t#S256":1}`, fnEmptyObject),
			fieldHash, section74,
		},
		"x5t#S256 short": {
			jws(headerStart+
				`"OCPPMessageTypedId":2,"x5t#S256":"c2ln"}`, fnEmptyObject),
			fieldHash, section74,
		},
		"x5t#S256 line break": {
			jws(headerStart+`"OCPPMessageTypedId":2,"x5t#S256":"`+
				encode(string(make([]byte, sha256.Size)))+`\n"}`,
				fnEmptyObject),
			fieldHash, section74,
		},
		"header not UTF-8": {
			jws(headerStart+`"OCPPMessageTypedId":2,"kid":"`+"\xff"+`"}`,
				fnEmptyObject),
			fieldProtected, section71,
		},
		"payload array": {jws(goodHeader, `[]`), fieldSignedPayload, section71},
		"payload text":  {jws(goodHeader, `{`), fieldSignedPayload, section71},
		"no signature": {
			protectedStart + encode(goodHeader) + `","payload":"e30"}`,
			fieldSignature, section71,
		},
	}
}

func TestExtractSigned_messageIdHeader(t *testing.T) {
	t.Parallel()

	header := `{"alg":"ES256","OCPPAction":"BootNotification",` +
		`"OCPPMessageTypedId":"19223201","x5t#S256":"` +
		encode(string(make([]byte, sha256.Size))) + `","kid":"k"}`

	normal, signature, err := ocpp201j.ExtractSigned(
		signedCall(t, protectedStart+encode(header)+`","payload":"`+
			encode(fnBootPayload)+`","signature":"c2ln","header":{"typ":"J"}}`),
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	if fnMustMarshal(t, normal) != fnMustMarshal(t, bootCall(t)) {
		t.Fatalf(fnErrFmtGotWant, fnMustMarshal(t, normal), fnBootPayload)
	}

	err = signature.Verify(&keys().ec256.PublicKey)
	checkSignatureError(
		t, err, ocpp201j.ErrInvalidSignature, fieldSignature, section72,
	)
}

func TestSignature_Verify_errors(t *testing.T) {
	t.Parallel()

	esSigned := mustSign(t, bootCall(t), esAlgorithm, keys().ec256)
	_, esSignature, _ := ocpp201j.ExtractSigned(esSigned)

	rsSigned := mustSign(
		t, bootCall(t), ocpp201j.SignatureAlgorithmRS256, keys().rsa,
	)
	_, rsSignature, _ := ocpp201j.ExtractSigned(rsSigned)

	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	otherEC := &other.PublicKey
	privateEC := keys().ec256
	rsaKey := &keys().rsa.PublicKey
	smallRSA := keys().smallRSA.public
	otherRSA := &mustRSA(t).PublicKey

	var (
		zero  ocpp201j.Signature
		noEC  *ecdsa.PublicKey
		noRSA *rsa.PublicKey
	)

	for name, test := range map[string]struct {
		signature ocpp201j.Signature
		key       crypto.PublicKey
		field     string
		section   string
	}{
		"zero":           {zero, nil, fieldAlgorithm, section73},
		"RSA key, ES256": {esSignature, rsaKey, fieldAlgorithm, section73},
		"other EC key":   {esSignature, otherEC, fieldSignature, section72},
		"small RSA key":  {rsSignature, smallRSA, fieldAlgorithm, section73},
		"EC key, RS256":  {rsSignature, otherEC, fieldAlgorithm, section73},
		"private EC key": {esSignature, privateEC, fieldAlgorithm, section73},
		"other RSA key":  {rsSignature, otherRSA, fieldSignature, section72},
		"no EC key":      {esSignature, noEC, fieldAlgorithm, section73},
		"empty EC key": {
			esSignature, &emptyECKey().PublicKey, fieldAlgorithm, section73,
		},
		"no RSA key": {rsSignature, noRSA, fieldAlgorithm, section73},
		"empty RSA key": {
			rsSignature, new(rsa.PublicKey), fieldAlgorithm, section73,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkSignatureError(
				t, test.signature.Verify(test.key),
				ocpp201j.ErrInvalidSignature, test.field, test.section,
			)
		})
	}
}

// mustRSA returns a new RSA key of rsaBits.
func mustRSA(t *testing.T) *rsa.PrivateKey {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, rsaBits)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return key
}

func TestSignature_Verify_tampered(t *testing.T) {
	t.Parallel()

	signed := mustSign(t, bootCall(t), esAlgorithm, keys().ec256)

	var members map[string]string

	err := json.Unmarshal(signed.Payload(), &members)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	members["payload"] = encode(`{"reason":"Triggered"}`)

	_, signature, err := ocpp201j.ExtractSigned(
		signedCall(t, fnMustMarshal(t, members)),
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	checkSignatureError(
		t, signature.Verify(&keys().ec256.PublicKey),
		ocpp201j.ErrInvalidSignature, fieldSignature, section72,
	)

	members["signature"] = encode("short")
	_, signature, _ = ocpp201j.ExtractSigned(
		signedCall(t, fnMustMarshal(t, members)),
	)

	checkSignatureError(
		t, signature.Verify(&keys().ec256.PublicKey),
		ocpp201j.ErrInvalidSignature, fieldSignature, section72,
	)
}

func TestAction_IsSigned(t *testing.T) {
	t.Parallel()

	for action, want := range map[ocpp201j.Action]bool{
		signedBoot:                      true,
		"Unknown-Signed":                true,
		"-Signed":                       false,
		ocpp201j.ActionBootNotification: false,
		"BootNotification-signed":       false,
	} {
		if action.IsSigned() != want {
			t.Fatalf(fnErrFmtGotWant, action.IsSigned(), want)
		}
	}
}

func TestSignatureAlgorithm(t *testing.T) {
	t.Parallel()

	for algorithm, want := range map[ocpp201j.SignatureAlgorithm]bool{
		ocpp201j.SignatureAlgorithmES256: true,
		ocpp201j.SignatureAlgorithmRS256: true,
		ocpp201j.SignatureAlgorithmRS384: true,
		"es256":                          false,
		"PS256":                          false,
		"":                               false,
	} {
		if algorithm.IsValid() != want {
			t.Fatalf(fnErrFmtGotWant, algorithm.IsValid(), want)
		}
	}

	if esAlgorithm.String() != "ES256" {
		t.Fatalf(fnErrFmtGotWantQ, esAlgorithm.String(), "ES256")
	}
}
