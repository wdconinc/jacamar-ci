package gitlabjwt

import (
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/gitwebapis"
	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_gitwebapis"
)

type jwtTest struct {
	encoded   string
	jobID     string
	serverURL string
	tlsFile   string
	expDelay  time.Duration
	targetEnv map[string]string

	claims Claims
	client gitwebapis.Client
	key    *rsa.PublicKey

	assertError     func(*testing.T, error)
	assertValidator func(*testing.T, Validator)
	assertClaims    func(*testing.T, Claims)
}

const (
	// testingJWT header/signature correct but missing claims.
	testingJWT = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6Imdyb3VwL3Byb2plY3QiLCJqb2JfaWQiOiIxMjMiLCJmZWRlcmF0ZWRfdXNlcm5hbWUiOiJmZWRfdXNlciIsImF1dGhfdG9rZW4iOiJ0b2szbiIsInN1YiI6ImpvYl8xMjMiLCJleHAiOjMyNDkxODIwMTYwfQ.YNwnj2o1vUptZRPRSk1xcX_fl80EMfwvqgV3twGiy8-b50TX3tVzKA9mw9vVAOfxpbGlzjpEoX38feR38pxJoG67u-GJTUbsHFcFQZRDH5VGNkiE5TpeExEef3nqlExq01sOrOxkjXLPbTOpIdm6Cwm79ZVJYJJHCJ5ampthB-P6ZIHA44zcYQa7WtZQ09sh17GlZEeaiceaOO3MQ_4CSzaQFPd2KHj8EgZzLVew4BP0xulEM1bsyEZIMHkMAn63caXlodoZBJi8gsV_yzqE-BcGrJGcLkenZ_qwwS8N_iC--2AWN9dwJ_jcguY88o866zvZ0iWaXQJ4aaPbIIeM9g"
	// workingJWT header/signature/claims correct.
	workingJWT = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6Imdyb3VwL3Byb2plY3QiLCJuYW1lc3BhY2VfaWQiOiIxMDAxIiwiam9iX2lkIjoiMTIzIiwicGlwZWxpbmVfaWQiOiI0NTYiLCJwcm9qZWN0X2lkIjoiMjAwMiIsInVzZXJfaWQiOiI3ODkiLCJ1c2VyX2VtYWlsIjoidXNlckBleGFtcGxlLmNvbSIsImZlZGVyYXRlZF91c2VybmFtZSI6ImZlZF91c2VyIiwiYXV0aF90b2tlbiI6InRvazNuIiwic3ViIjoiam9iXzEyMyIsImV4cCI6NDEwMjQ3MzY2MSwibmJmIjoxNjA5NDYyODYxfQ.G4gccOuvfrqZDA78jxLKPa7Wic9OvcWcrkP-w6o9hdlW0keUDMS0IywuecziEaInjyyvXKIhNAY1dn6klDI2rVjMF9MuyBhO5gM7YfB6elDibyy1B10JtiCyX7ZdcLKxuVVuntN-AbQgAUoGIDgwgnkDFNr1HxKSBYJocibe14uDlV8lcOqIdJ8L-88ypzdlS-uyCf21-itfqb27dSY3Fm5RKNt6fkLuw5N4BqghxtyUm9Iz1pOHRQQaQWYPRcP25yfmdVCX59gLdEwbOXv9xnyQL65sBW62ZuE4ylz2lLyypG4SrRwogrZyGbb2Xyv9GDwtCNEEoFDdN3Ccs242YQ"
	// badSubject header/signature correct but subject (sub) incorrect in claims.
	badSubject = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6Imdyb3VwL3Byb2plY3QiLCJuYW1lc3BhY2VfaWQiOiIxMDAxIiwiam9iX2lkIjoiMTIzIiwicGlwZWxpbmVfaWQiOiI0NTYiLCJwcm9qZWN0X2lkIjoiMjAwMiIsInVzZXJfaWQiOiI3ODkiLCJ1c2VyX2VtYWlsIjoidXNlckBleGFtcGxlLmNvbSIsImZlZGVyYXRlZF91c2VybmFtZSI6ImZlZF91c2VyIiwiYXV0aF90b2tlbiI6InRvazNuIiwic3ViIjoiam9iXzQ1NiIsImV4cCI6NDEwMjQ3MzY2MSwibmJmIjoxNjA5NDYyODYxfQ.C6KYLlAzCPviMwWoucVrsaba55nkTk6Z0-bkB7rgYxSw72T2rX1GdKCJE5u-cnoFUPFC3l3hJWNSfCTIG5EFBk30iA3ZF-MeJhRUEEf6xnQxjdDWljzJ6rXM0Kkv1fVyu9LXxgu5vbZ6-LybqGZpfXMoxEIV18Ru6cjCKjfW7Z5guHXUH8zeh2uzWROffENU50xz3v1mxRPbUwRdEGXlTjI4jBLhsFKYsVtSHfRmxFxS7a7I7kzujdouyEhxl8HNJpzjw-umaNtRLxb6BfQw1ASBVIZai-lgSYNS7v4X76-kkydOudiXK53_vvG7s8aXfBxOiz1izvgcOEkVu_BFFA"
	// missingNBF lacks a defined NotBefore field
	missingNBF = "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6Imdyb3VwL3Byb2plY3QiLCJuYW1lc3BhY2VfaWQiOiIxMDAxIiwiam9iX2lkIjoiMTIzIiwicGlwZWxpbmVfaWQiOiI0NTYiLCJwcm9qZWN0X2lkIjoiMjAwMiIsInVzZXJfaWQiOiI3ODkiLCJ1c2VyX2VtYWlsIjoidXNlckBleGFtcGxlLmNvbSIsImZlZGVyYXRlZF91c2VybmFtZSI6ImZlZF91c2VyIiwiYXV0aF90b2tlbiI6InRvazNuIiwic3ViIjoiam9iXzQ1NiIsImV4cCI6NDEwMjQ3MzY2MX0.akMvfW2fZc_pj2QIVyxcRBoI5rO0-__QkXiPxOurtZSyBQBC3MXe1qN31Oi-XP3rfzxftpyqOT6qGBLoCvoud2jl_eDrbqN05tmCnraI-zljIFaF6jv8QClI1TK9Pq-sN21ImN3-W6seqhaa6LqGSLwkCE3N6810O5t7xjITmIO5O-9paRhqoH6T_cUXHYAOdPxKDpuyo9VRLMBM8f8rRlsLeTy-VAwUnbz9wf18_3feqcaa_nKG6sfnmJ4nRki5e6oHbb2zKRT50TUOnKgNUcJpXT-8gyx5gp1bKHtnWeFlngedBRaUaSuPt4fXalDcYB4BK-nzBq-tIlriGj1ENg"
	// hsJWT signed with HS256
	hsJWT = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6Imdyb3VwL3Byb2plY3QiLCJuYW1lc3BhY2VfaWQiOiIxMDAxIiwiam9iX2lkIjoiMTIzIiwicGlwZWxpbmVfaWQiOiI0NTYiLCJwcm9qZWN0X2lkIjoiMjAwMiIsInVzZXJfaWQiOiI3ODkiLCJ1c2VyX2VtYWlsIjoidXNlckBleGFtcGxlLmNvbSIsImZlZGVyYXRlZF91c2VybmFtZSI6ImZlZF91c2VyIiwiYXV0aF90b2tlbiI6InRvazNuIiwic3ViIjoiam9iXzEyMyIsImV4cCI6MzI0OTE4MjAxNjB9.o4K2IPC77pcecydgIgPLb1fCYjMwSejkjeuGoNITx_Q"
)

func TestOptions_NewValidator(t *testing.T) {
	tlsFile := t.TempDir() + "/ca.file"
	_ = ioutil.WriteFile(tlsFile, []byte(`-----BEGIN CERTIFICATE-----
example...
-----END CERTIFICATE-----
`), 0700)

	tests := map[string]jwtTest{
		"properly formatted CI_JOB_JWT": {
			jobID:     "1",
			serverURL: "https://gitlab.example.gov/",
			encoded:   "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJoZWxsbyI6IndvbHJkIn0.sm0r7FOR-HZe3FhWcTnYq-ZiMMNRXY03fKH8w298WeE",
			assertValidator: func(t *testing.T, v Validator) {
				assert.NotNil(t, v)
				assert.Equal(t, "https://gitlab.example.gov/-/jwks", v.(job).jwksURL)
			},
		},
		"server URL does not have backslash suffix": {
			jobID:     "1",
			serverURL: "https://gitlab.example.gov",
			encoded:   "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJoZWxsbyI6IndvbHJkIn0.sm0r7FOR-HZe3FhWcTnYq-ZiMMNRXY03fKH8w298WeE",
			assertValidator: func(t *testing.T, v Validator) {
				assert.NotNil(t, v)
				assert.Equal(t, "https://gitlab.example.gov/-/jwks", v.(job).jwksURL)
			},
		},
		"server specified in URL path": {
			serverURL: "https://example.gov/gitlab/",
			assertValidator: func(t *testing.T, v Validator) {
				assert.NotNil(t, v)
				assert.Equal(t, "https://example.gov/gitlab/-/jwks", v.(job).jwksURL)
			},
		},
		"no jobid properly formatted jwt": {
			serverURL: "https://gitlab.example.gov/",
			encoded:   "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJoZWxsbyI6IndvbHJkIn0.sm0r7FOR-HZe3FhWcTnYq-ZiMMNRXY03fKH8w298WeE",
			assertValidator: func(t *testing.T, v Validator) {
				assert.NotNil(t, v)
				assert.Equal(t, "https://gitlab.example.gov/-/jwks", v.(job).jwksURL)
			},
		},
		"invalid tls file specified": {
			tlsFile: t.TempDir() + "/no.crt",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"valid tls file": {
			jobID:     "1",
			serverURL: "https://gitlab.example.gov/",
			encoded:   "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJoZWxsbyI6IndvbHJkIn0.sm0r7FOR-HZe3FhWcTnYq-ZiMMNRXY03fKH8w298WeE",
			tlsFile:   tlsFile,
			assertValidator: func(t *testing.T, v Validator) {
				assert.NotNil(t, v)
			},
		},
		"exp delay captured": {
			expDelay: 30 * time.Minute,
			assertValidator: func(t *testing.T, v Validator) {
				assert.Equal(t, v.(job).expDelay, 30*time.Minute)
			},
		},
		"delay surpasses maximum": {
			expDelay: 24 * time.Hour,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, fmt.Sprintf("configured ExpDelay surpass maximum %v duration", maxDelay))
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Options{
				JobID:     tt.jobID,
				TLSCAFile: tt.tlsFile,
				ExpDelay:  tt.expDelay,
			}.NewValidator(tt.encoded, tt.serverURL)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertValidator != nil {
				tt.assertValidator(t, got)
			}
		})
	}
}

func Test_job_Parse(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_gitwebapis.NewMockClient(ctrl)
	m.EXPECT().NoAuthGetJSON("test.bad/-/jwks", &WebKeySet{}).
		Return(errors.New("bad request message"))
	m.EXPECT().NoAuthGetJSON("test.alg/-/jwks", &WebKeySet{}).DoAndReturn(
		func(tarURL string, v interface{}) interface{} {
			_ = json.NewDecoder(
				strings.NewReader(`{"keys":[{"kty":"RSA","kid":"test","e":"AQAB","n":"nzyis1ZjfNB0bBgKFMSvvkTtwlvBsaJq7S5wA-kzeVOVpVWwkWdVha4s38XM_pa_yr47av7-z3VTmvDRyAHcaT92whREFpLv9cj5lTeJSibyr_Mrm_YtjCZVWgaOYIhwrXwKLqPr_11inWsAkfIytvHWTxZYEcXLgAXFuUuaS3uF9gEiNQwzGTU1v0FqkqTBr4B8nW3HCN47XUu0t8Y0e-lf4s4OxQawWD79J9_5d3Ry0vbV3Am1FtGJiJvOwRsIfVChDpYStTcHTCMqtvWbV6L11BWkpzGXSW4Hv43qa-GSYOD2QU68Mb59oSk2OB-BtOLpJofmbGEGgvmwyCI9Mw","use":"sig","alg":"RS512"}]}`),
			).Decode(v)
			return nil
		},
	)
	m.EXPECT().NoAuthGetJSON("test.no-exponent/-/jwks", &WebKeySet{}).DoAndReturn(
		func(tarURL string, v interface{}) interface{} {
			_ = json.NewDecoder(
				strings.NewReader(`{"keys":[{"kty":"RSA","kid":"test","n":"nzyis1ZjfNB0bBgKFMSvvkTtwlvBsaJq7S5wA-kzeVOVpVWwkWdVha4s38XM_pa_yr47av7-z3VTmvDRyAHcaT92whREFpLv9cj5lTeJSibyr_Mrm_YtjCZVWgaOYIhwrXwKLqPr_11inWsAkfIytvHWTxZYEcXLgAXFuUuaS3uF9gEiNQwzGTU1v0FqkqTBr4B8nW3HCN47XUu0t8Y0e-lf4s4OxQawWD79J9_5d3Ry0vbV3Am1FtGJiJvOwRsIfVChDpYStTcHTCMqtvWbV6L11BWkpzGXSW4Hv43qa-GSYOD2QU68Mb59oSk2OB-BtOLpJofmbGEGgvmwyCI9Mw", "use":"sig","alg":"RS256"}]}`),
			).Decode(v)
			return nil
		},
	)
	m.EXPECT().NoAuthGetJSON("test.no-modulus/-/jwks", &WebKeySet{}).DoAndReturn(
		func(tarURL string, v interface{}) interface{} {
			_ = json.NewDecoder(
				strings.NewReader(`{"keys":[{"kty":"RSA","kid":"test","e":"AQAB","use":"sig","alg":"RS256"}]}`),
			).Decode(v)
			return nil
		},
	)
	m.EXPECT().NoAuthGetJSON("test.missing/-/jwks", &WebKeySet{}).DoAndReturn(
		func(tarURL string, v interface{}) interface{} {
			_ = json.NewDecoder(
				strings.NewReader(`{"keys":[{"kty":"RSA","kid":"missing","e":"AQAB","n":"nzyis1ZjfNB0bBgKFMSvvkTtwlvBsaJq7S5wA-kzeVOVpVWwkWdVha4s38XM_pa_yr47av7-z3VTmvDRyAHcaT92whREFpLv9cj5lTeJSibyr_Mrm_YtjCZVWgaOYIhwrXwKLqPr_11inWsAkfIytvHWTxZYEcXLgAXFuUuaS3uF9gEiNQwzGTU1v0FqkqTBr4B8nW3HCN47XUu0t8Y0e-lf4s4OxQawWD79J9_5d3Ry0vbV3Am1FtGJiJvOwRsIfVChDpYStTcHTCMqtvWbV6L11BWkpzGXSW4Hv43qa-GSYOD2QU68Mb59oSk2OB-BtOLpJofmbGEGgvmwyCI9Mw", "use":"sig","alg":"RS256"}]}`),
			).Decode(v)
			return nil
		},
	)
	m.EXPECT().NoAuthGetJSON("test.pass/-/jwks", &WebKeySet{}).DoAndReturn(
		func(tarURL string, v interface{}) interface{} {
			_ = json.NewDecoder(
				strings.NewReader(`{"keys":[{"kty":"RSA","kid":"test","e":"AQAB","n":"u1SU1LfVLPHCozMxH2Mo4lgOEePzNm0tRgeLezV6ffAt0gunVTLw7onLRnrq0_IzW7yWR7QkrmBL7jTKEn5u-qKhbwKfBstIs-bMY2Zkp18gnTxKLxoS2tFczGkPLPgizskuemMghRniWaoLcyehkd3qqGElvW_VDL5AaWTg0nLVkjRo9z-40RQzuVaE8AkAFmxZzow3x-VJYKdjykkJ0iT9wCS0DRTXu269V264Vf_3jvredZiKRkgwlL9xNAwxXFg0x_XFw005UWVRIkdgcKWTjpBP2dPwVZ4WWC-9aGVd-Gyn1o0CLelf4rEjGoXbAAEgAqeGUxrcIlbjXfbcmw", "use":"sig","alg":"RS256"}]}`),
			).Decode(v)
			return nil
		},
	).AnyTimes()

	tests := map[string]jwtTest{
		"invalid base64 encoded jwt provided": {
			encoded: "eyJ:)y.eyJoZWx.sm0r7FO",
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"unable to Unmarshal header, integer provided instead of string": {
			encoded: "eyJhbGciOiJQUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6MTIzNH0.segment.segment",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"unable to validate JWT header: json: cannot unmarshal number into Go struct field Header.kid of type string",
				)
			},
		},
		"unsupported header 'alg' defined": {
			encoded: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IjEyMzQifQ.segment.segment",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"unable to validate JWT header: Key: 'Header.Alg' Error:Field validation for 'Alg' failed on the 'startswith' tag",
				)
			},
		},
		"malicious header 'kid' defined": {
			encoded: "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6IiQobWFsaWNpb3VzKSJ9.segment.segment",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"unable to validate JWT header: Key: 'Header.Kid' Error:Field validation for 'Kid' failed on the 'kid' tag",
				)
			},
		},
		"no header 'kid' defined": {
			encoded: "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.segment.segment",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"unable to validate JWT header: Key: 'Header.Kid' Error:Field validation for 'Kid' failed on the 'kid' tag",
				)
			},
		},
		"jwks endpoint bad request": {
			encoded:   testingJWT,
			serverURL: "test.bad/-/jwks",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to retrieve key from JWKS endpoint: bad request message")
			},
		},
		"kid identified but incorrect alg specified": {
			encoded:   testingJWT,
			serverURL: "test.alg/-/jwks",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"unable to retrieve key from JWKS endpoint: algorithm expected by JWKS (RS512) does not match JWT (RS256)",
				)
			},
		},
		"no E (exponent) found in keys": {
			encoded:   workingJWT,
			serverURL: "test.no-exponent/-/jwks",
			jobID:     "123",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to retrieve key from JWKS endpoint: failed to identify public key, verify JWKS algorithm type")
			},
		},
		"no N (modulus) found in keys": {
			encoded:   workingJWT,
			serverURL: "test.no-modulus/-/jwks",
			jobID:     "123",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to retrieve key from JWKS endpoint: failed to identify public key, verify JWKS algorithm type")
			},
		},
		"missing kid": {
			encoded:   workingJWT,
			serverURL: "test.missing/-/jwks",
			jobID:     "123",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to retrieve key from JWKS endpoint: no matching entry for kid test found")
			},
		},
		"successfully parse jwt and claims": {
			encoded:   workingJWT,
			serverURL: "test.pass/-/jwks",
			jobID:     "123",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertClaims: func(t *testing.T, c Claims) {
				c.OverrideClaims = OverrideClaims{}

				assert.Equal(t, Claims{
					UserLogin:      "user",
					UserEmail:      "user@example.com",
					ProjectPath:    "group/project",
					ProjectID:      "2002",
					JobID:          "123",
					PipelineID:     "456",
					PipelineSource: "",
					UserID:         "789",
					FedUserName:    "fed_user",
					AuthToken:      "tok3n",
					NamespaceID:    "1001",
				}, c)
			},
		},
		"stolen jwt": {
			encoded:   workingJWT,
			serverURL: "test.pass/-/jwks",
			jobID:     "456",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "stolen JWT detected")
			},
		},
		"incorrect signing method": {
			encoded:   hsJWT,
			serverURL: "test.pass/-/jwks",
			jobID:     "123",
			client:    m,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to validate JWT header: Key: 'Header.Alg' Error:Field validation for 'Alg' failed on the 'startswith' tag")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := job{
				encoded: tt.encoded,
				jobID:   tt.jobID,
				jwksURL: tt.serverURL,
				client:  tt.client,
			}.Parse()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertClaims != nil {
				tt.assertClaims(t, got)
			}
		})
	}
}

func Test_job_parseClaims(t *testing.T) {
	n := new(big.Int)
	n, _ = n.SetString("23648271657106453702098841732073788291532737392306604587860650446757306564466381364830857011274527540070651468113486960514163897275777177717466786889375898552139336877707065290374442122684104815548349922622578914529273358894676394378991537856270829263472326566033341246002906926997050938988620778948738899041359146495682618114997520066322627837153551839387802883674510090916769974408762318103732102388373033874929324912398478133782307860465417827258830278539823429425375765133083338284554227468113368339505638355776984713752572292451297353783196607813958264972715696721578480782668352225529538321595051179616947854491", 10)
	public := &rsa.PublicKey{
		N: n,
		E: 65537,
	}

	tests := map[string]jwtTest{
		"successfully parse jwt and claims": {
			encoded: workingJWT,
			jobID:   "123",
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertClaims: func(t *testing.T, c Claims) {
				c.OverrideClaims = OverrideClaims{}

				assert.Equal(t, Claims{
					UserLogin:      "user",
					ProjectPath:    "group/project",
					JobID:          "123",
					NamespaceID:    "1001",
					ProjectID:      "2002",
					UserEmail:      "user@example.com",
					PipelineSource: "",
					PipelineID:     "456",
					UserID:         "789",
					FedUserName:    "fed_user",
					AuthToken:      "tok3n",
				}, c)
			},
		},
		"different job id provided via jwt and runner": {
			encoded: workingJWT,
			jobID:   "456",
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "stolen JWT detected")
			},
		},
		"invalid job claims in jwt": {
			encoded: "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6InNsdWcvdGVzdCIsImpvYl9pZCI6MTIzLCJleHAiOjMyNDkxODIwMTYwfQ.GCZ02BpMdbUkXrXCd1zBZWWco7p8QMPXjRdxCb9ICGeGxxtxF4eUeYgjz-5XFLyLUuL3JbxuT5atm8ckMR_DUr6Ami6knDGFvWUjHD007RT9lUghBdqDOp--2eTNRbI4ivwU87oC-sfKx9F9X9CTTN85fLQesx6STm7GQRzHMFJCmMN2p0fdxAZMQcmoSJioe7YYLxPvNyu4ylHYZHA6WJ0FzEwUj23R1Cwm74H59b4O47DSILH8T49lEJRvp_WGYkFPhREnldYcQtWX0BJHL-hrpYfUy6WjQdviPj_X7jnKmsG5madX_dkvWDRRQ_0SLfeqiQlG6pqpAEjjMGlnoA",
			jobID:   "123",
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"json: cannot unmarshal number into Go struct field Claims.job_id of type string",
				)
			},
		},
		"expired jwt provided": {
			encoded: "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6Imdyb3VwL3Byb2plY3QiLCJuYW1lc3BhY2VfaWQiOiIxMDAxIiwiam9iX2lkIjoiMTIzIiwicGlwZWxpbmVfaWQiOiI0NTYiLCJwcm9qZWN0X2lkIjoiMjAwMiIsInVzZXJfaWQiOiI3ODkiLCJ1c2VyX2VtYWlsIjoidXNlckBleGFtcGxlLmNvbSIsImZlZGVyYXRlZF91c2VybmFtZSI6ImZlZF91c2VyIiwiYXV0aF90b2tlbiI6InRvazNuIiwic3ViIjoiam9iXzEyMyIsImV4cCI6OTY2NzI0OTY4fQ.AIhO38b9z253o5sR4BEXQEKKotNSjXtUsL8dp4nBy5gSrKWvjXpC5diKriIon46DR77a2ibqyk0XzLdjU-yL0JJ2EE4TF7HIiCSeQpIzENssaidhWUz2WT-pmNL8kwUmFMBOIa2L-6WhtqXx54V1qatnl8T0vVjlb1rzvGDbDWeyEnI_FKkJ05OQTWUk2JNx8bMSOXnuounTWDUM-mlPcfdV-hdJvVdO621yuvqiBpLZebTCcJazI2YauSV024-OkrBOAlPkbU9CF7IYWgA1QjqUrTXqzd2_CmQb-gbX01NgXNf8KILgY8daFnoqCHzcnASjKyz3_wx3IGulF9D1Fg",
			jobID:   "123",
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
				if err != nil {
					assert.Contains(t, err.Error(), "token expired by")
				}
			},
		},
		"empty jwt payload": {
			encoded: "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6InRlc3QifQ.eyJ1c2VyX2xvZ2luIjoidXNlciIsInByb2plY3RfcGF0aCI6Imdyb3VwL3Byb2plY3QiLCJuYW1lc3BhY2VfaWQiOiIxMDAxIiwiam9iX2lkIjoiMTIzIiwicGlwZWxpbmVfaWQiOiI0NTYiLCJwcm9qZWN0X2lkIjoiMjAwMiIsInVzZXJfaWQiOiI3ODkiLCJ1c2VyX2VtYWlsIjoidXNlckBleGFtcGxlLmNvbSIsImZlZGVyYXRlZF91c2VybmFtZSI6ImZlZF91c2VyIiwiYXV0aF90b2tlbiI6InRvazNuIiwic3ViIjoiam9iXzEyMyJ9.RpOSVPNgvoIDceZdnN1Myiavym7rFMdm0glsvfbevR44r2OpbX2voABcP0ySJxN7sPzq7LVzr55Yq-FL9zGs0m8vSgHLaBLbnm2EN20vL58YwtML0DaO1AI4sukWEMiFCkt1XAgRbDIQ9JNKmHgQM-JQKvxsc9bWXuJIroLB5RwvZFCWZaMW2Bta9PEA5AoK-ulVjqnPufDE5Zgy76FHFGzdHMS1-aeJVZWJe2CYBoapbncvFcNLdWtX7YBFTPjmsFkh0zTiYVCtkqbtnARweLwDw90bRfrplIavnhj7HB2wgfyxBt6erszGP6SkgVqnoF4oolbxL2creNU5mfmOpQ",
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "missing expiration (exp)")
			},
		},
		"incorrect jwt subject": {
			encoded: badSubject,
			jobID:   "123",
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"subject (sub) conflicts with JobID",
				)
			},
		},
		"missing jwt nbf": {
			encoded: missingNBF,
			jobID:   "123",
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t,
					err,
					"missing not valid before (nbf)",
				)
			},
		},
		"incorrect signing method": {
			encoded: hsJWT,
			key:     public,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unexpected signing method: HS256")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			j := job{
				encoded: tt.encoded,
				jobID:   tt.jobID,
			}

			got, err := j.parseClaims(tt.key)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertClaims != nil {
				tt.assertClaims(t, got)
			}
		})
	}
}

func Test_modulus_UnmarshalJSON(t *testing.T) {
	tests := map[string]struct {
		data       []byte
		assertErr  func(*testing.T, error)
		assertData func(*testing.T, *big.Int)
	}{
		"failed to unmarshal": {
			data: []byte(""),
			assertErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unexpected end of JSON input")
			},
		},
		"unsupported data type": {
			data: []byte(`{"hello":"world", "num":42}`),
			assertErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, "json: cannot unmarshal object into Go value of type string")
			},
		},
		"working encoded value": {
			data: []byte(`"nzyis1ZjfNB0bBgKFMSvvkTtwlvBsaJq7S5wA-kzeVOVpVWwkWdVha4s38XM_pa_yr47av7-z3VTmvDRyAHcaT92whREFpLv9cj5lTeJSibyr_Mrm_YtjCZVWgaOYIhwrXwKLqPr_11inWsAkfIytvHWTxZYEcXLgAXFuUuaS3uF9gEiNQwzGTU1v0FqkqTBr4B8nW3HCN47XUu0t8Y0e-lf4s4OxQawWD79J9_5d3Ry0vbV3Am1FtGJiJvOwRsIfVChDpYStTcHTCMqtvWbV6L11BWkpzGXSW4Hv43qa-GSYOD2QU68Mb59oSk2OB-BtOLpJofmbGEGgvmwyCI9Mw"`),
			assertErr: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertData: func(t *testing.T, i *big.Int) {
				bi, _ := new(big.Int).SetString("20101790993208644745807976729182597941929355612162354360099435269825087678371993244844234893013558555686015831335725398637423399304205115261083991022355813201997154499053064318477614909646953959855907663206692927300016800053636628573275271404089122405985685162285559162700174320318326821436949689956974724260182115938767812249391575639780973664572557729842107578524708525191776956150194917696738395922018602710772475751229671360413648976296942707837850780316509559008920087532825564663621482064344153450826739561548502662708814824842358869389530164169290288156380027449103702069177196558531588515097343487007237750067", 0)
				assert.Equal(t, bi, i)
			},
		},
		"invalid base64 encoding": {
			data: []byte(`"nzyis1ZjfNB0bBgKFMSvvkTtwlvBsaJq7S5wA-kzeVOVpVWwkWdVha4s38XM_pa_yr47av7-z3VTmvDRyAHcaT92whREFpLv9cj5lTeJSibyr_Mrm_YtjCZVWgaOYIhwrXwKLqPr_11inWsAkfIytvHWTxZYEcXLgAXFuUuaS3uF9gEiNQwzGTU1v0FqkqTBr4B8nW3HCN47XUu0t8Y0e-lf4s4OxQawWD79J9_5d3Ry0vbV3Am1FtGJiJvOwRsIfVChDpYStTcHTCMqtvWbV6L11BWkpzGXSW4Hv43qa-GSYOD2QU68Mb59oSk2OB-BtOLpJofmbGEGgvmwyCI9Mwu/"`),
			assertErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, "illegal base64 data at input byte 343")
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := &modulus{}
			err := m.UnmarshalJSON(tt.data)

			if tt.assertErr != nil {
				tt.assertErr(t, err)
			}
			if tt.assertData != nil {
				tt.assertData(t, m.data)
			}
		})
	}
}

func Test_exponent_UnmarshalJSON(t *testing.T) {
	tests := map[string]struct {
		data       []byte
		assertErr  func(*testing.T, error)
		assertData func(*testing.T, int)
	}{
		"failed to unmarshal": {
			data: []byte(""),
			assertErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unexpected end of JSON input")
			},
		},
		"failed to convert int": {
			data: []byte(`-1`),
			assertErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, "json: cannot unmarshal number into Go value of type string")
			},
		},
		"unsupported data type": {
			data: []byte(`{"hello":"world", "num":42}`),
			assertErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, "json: cannot unmarshal object into Go value of type string")
			},
		},
		"working encoded value": {
			data: []byte(`"AQAB"`),
			assertErr: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertData: func(t *testing.T, i int) {
				assert.Equal(t, 65537, i)
			},
		},
		"invalid base64 encoding": {
			data: []byte(`"nzyis1ZjfNB0bBgKFMSvvkTtwlvBsaJq7S5wA-kzeVOVpVWwkWdVha4s38XM_pa_yr47av7-z3VTmvDRyAHcaT92whREFpLv9cj5lTeJSibyr_Mrm_YtjCZVWgaOYIhwrXwKLqPr_11inWsAkfIytvHWTxZYEcXLgAXFuUuaS3uF9gEiNQwzGTU1v0FqkqTBr4B8nW3HCN47XUu0t8Y0e-lf4s4OxQawWD79J9_5d3Ry0vbV3Am1FtGJiJvOwRsIfVChDpYStTcHTCMqtvWbV6L11BWkpzGXSW4Hv43qa-GSYOD2QU68Mb59oSk2OB-BtOLpJofmbGEGgvmwyCI9Mwu/"`),
			assertErr: func(t *testing.T, err error) {
				assert.EqualError(t, err, "illegal base64 data at input byte 343")
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			e := &exponent{}
			err := e.UnmarshalJSON(tt.data)

			if tt.assertErr != nil {
				tt.assertErr(t, err)
			}
			if tt.assertData != nil {
				tt.assertData(t, e.data)
			}
		})
	}
}

func Test_Validator_GitLabJWT(t *testing.T) {
	tlsFile := os.Getenv("CI_SERVER_TLS_CA_FILE")
	encoded := os.Getenv("CI_JOB_JWT")
	server := os.Getenv("CI_SERVER_URL")
	jobID := os.Getenv("CI_JOB_ID")

	if tlsFile == "" && encoded == "" && server == "" {
		t.Skip("required CI env not found")
	}

	t.Run("test full workflow during GitLab CI", func(t *testing.T) {
		got, err := Options{
			JobID:     jobID,
			TLSCAFile: tlsFile,
		}.NewValidator(encoded, server)

		assert.NoError(t, err)
		if err == nil {
			claims, err := got.Parse()
			assert.NoError(t, err)
			assert.Equal(t, jobID, claims.JobID)
		}
	})
}
