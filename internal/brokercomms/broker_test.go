package brokercomms

import (
	"errors"
	"net/http"
	"os"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_brokercomms"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_logging"
	jacamartst "gitlab.com/ecp-ci/jacamar-ci/tools/jacamar-testing"
)

type brokerTests struct {
	username string
	cfg      configure.Broker
	req      envparser.RequiredEnv
	reg      Registerer

	assertError      func(*testing.T, error)
	assertRegisterer func(*testing.T, Registerer)
}

func createPEM(t *testing.T) string {
	// Key from jwt.io (already publicly available).
	key := `-----BEGIN RSA PRIVATE KEY-----
MIIEogIBAAKCAQEAnzyis1ZjfNB0bBgKFMSvvkTtwlvBsaJq7S5wA+kzeVOVpVWw
kWdVha4s38XM/pa/yr47av7+z3VTmvDRyAHcaT92whREFpLv9cj5lTeJSibyr/Mr
m/YtjCZVWgaOYIhwrXwKLqPr/11inWsAkfIytvHWTxZYEcXLgAXFuUuaS3uF9gEi
NQwzGTU1v0FqkqTBr4B8nW3HCN47XUu0t8Y0e+lf4s4OxQawWD79J9/5d3Ry0vbV
3Am1FtGJiJvOwRsIfVChDpYStTcHTCMqtvWbV6L11BWkpzGXSW4Hv43qa+GSYOD2
QU68Mb59oSk2OB+BtOLpJofmbGEGgvmwyCI9MwIDAQABAoIBACiARq2wkltjtcjs
kFvZ7w1JAORHbEufEO1Eu27zOIlqbgyAcAl7q+/1bip4Z/x1IVES84/yTaM8p0go
amMhvgry/mS8vNi1BN2SAZEnb/7xSxbflb70bX9RHLJqKnp5GZe2jexw+wyXlwaM
+bclUCrh9e1ltH7IvUrRrQnFJfh+is1fRon9Co9Li0GwoN0x0byrrngU8Ak3Y6D9
D8GjQA4Elm94ST3izJv8iCOLSDBmzsPsXfcCUZfmTfZ5DbUDMbMxRnSo3nQeoKGC
0Lj9FkWcfmLcpGlSXTO+Ww1L7EGq+PT3NtRae1FZPwjddQ1/4V905kyQFLamAA5Y
lSpE2wkCgYEAy1OPLQcZt4NQnQzPz2SBJqQN2P5u3vXl+zNVKP8w4eBv0vWuJJF+
hkGNnSxXQrTkvDOIUddSKOzHHgSg4nY6K02ecyT0PPm/UZvtRpWrnBjcEVtHEJNp
bU9pLD5iZ0J9sbzPU/LxPmuAP2Bs8JmTn6aFRspFrP7W0s1Nmk2jsm0CgYEAyH0X
+jpoqxj4efZfkUrg5GbSEhf+dZglf0tTOA5bVg8IYwtmNk/pniLG/zI7c+GlTc9B
BwfMr59EzBq/eFMI7+LgXaVUsM/sS4Ry+yeK6SJx/otIMWtDfqxsLD8CPMCRvecC
2Pip4uSgrl0MOebl9XKp57GoaUWRWRHqwV4Y6h8CgYAZhI4mh4qZtnhKjY4TKDjx
QYufXSdLAi9v3FxmvchDwOgn4L+PRVdMwDNms2bsL0m5uPn104EzM6w1vzz1zwKz
5pTpPI0OjgWN13Tq8+PKvm/4Ga2MjgOgPWQkslulO/oMcXbPwWC3hcRdr9tcQtn9
Imf9n2spL/6EDFId+Hp/7QKBgAqlWdiXsWckdE1Fn91/NGHsc8syKvjjk1onDcw0
NvVi5vcba9oGdElJX3e9mxqUKMrw7msJJv1MX8LWyMQC5L6YNYHDfbPF1q5L4i8j
8mRex97UVokJQRRA452V2vCO6S5ETgpnad36de3MUxHgCOX3qL382Qx9/THVmbma
3YfRAoGAUxL/Eu5yvMK8SAt/dJK6FedngcM3JEFNplmtLYVLWhkIlNRGDwkg3I5K
y18Ae9n7dHVueyslrb6weq7dTkYDi3iOYRW8HRkIQh06wEdbxt0shTzAJvvCQfrB
jg/3747WSsf/zBTcHihTRBdAv6OmdhV4/dD5YBfLAkLrd+mX7iE=
-----END RSA PRIVATE KEY-----`

	return jacamartst.WriteTmpFile(t, "broker-pem-", key)
}

func TestNewJob(t *testing.T) {
	pem := createPEM(t)
	defer os.Remove(pem)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	slog := mock_logging.NewMockLogger(ctrl)
	slog.EXPECT().Debug(
		gomock.Eq("failed fetchKey (/invalid/key/file/): open /invalid/key/file/: no such file or directory"),
	).Times(1)

	tests := map[string]brokerTests{
		"unsupported none algorithm type defined": {
			cfg: configure.Broker{
				Alg: "none",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"unsupported alg (none) defined for broker configuration",
				)
			},
		},
		"HMAC (HS256) unsupported": {
			username: "user",
			cfg: configure.Broker{
				Alg: "HS256",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"unsupported alg (HS256) defined for broker configuration",
				)
			},
		},
		"RSA (RS256) signed JWT successfully created": {
			username: "user",
			cfg: configure.Broker{
				Alg:     "RS256",
				Kid:     "test123",
				PEMFile: pem,
			},
			req: envparser.RequiredEnv{
				JobID:    "123",
				JobToken: "T0k3n",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertRegisterer: func(t *testing.T, r Registerer) {
				// exp/nbf are set we can't check against a static value
				encoded := r.JacamarJWT()
				assert.NotZero(t, encoded, "empty encoded jwt returned")
			},
		},
		"RSA (RS256) failed to fetch key": {
			username: "user",
			cfg: configure.Broker{
				Alg:     "RS256",
				Kid:     "test123",
				PEMFile: "/invalid/key/file/",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"failed to retrieve PEM, please verify RSA configuration",
				)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := NewJob(tt.cfg, tt.req, tt.username, slog)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertRegisterer != nil {
				tt.assertRegisterer(t, got)
			}
		})
	}
}

func mockRSA(url, pem string) Registerer {
	reg, _ := NewJob(
		configure.Broker{
			Alg:     "RS256",
			Kid:     "test123",
			PEMFile: pem,
			URL:     url,
		},
		envparser.RequiredEnv{
			JobID:    "123",
			JobToken: "token",
			CIJobJWT: "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9.eyJoZWxsbyI6IndvbHJkIn0.sm0r7FOR-HZe3FhWcTnYq-ZiMMNRXY03fKH8w298WeE",
		},
		"test",
		nil,
	)
	return reg
}

func TestRSA_PostJWT(t *testing.T) {
	pem := createPEM(t)
	defer os.Remove(pem)

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_brokercomms.NewMockHTTPClient(ctrl)
	m.EXPECT().Do(jacamartst.NewURL("bad-request.localhost/-/broker/job")).
		Return(&http.Response{
			Status:     "400 Bad Request",
			StatusCode: http.StatusBadRequest,
			Body:       &jacamartst.ClosingBuffer{},
		}, nil).Times(1)
	m.EXPECT().Do(jacamartst.NewURL("error.localhost/-/broker/job")).
		Return(nil, errors.New("error message")).Times(1)
	m.EXPECT().Do(jacamartst.NewURL("created.localhost/-/broker/job")).
		Return(&http.Response{
			Status:     "201 Created",
			StatusCode: http.StatusCreated,
			Body:       &jacamartst.ClosingBuffer{},
		}, nil).Times(1)
	client = m

	tests := map[string]brokerTests{
		"bad http request (400) encountered": {
			reg: mockRSA("bad-request.localhost/", pem),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(
					t, err,
					"failed to post job data to broker, 400 Bad Request",
				)
			},
		},
		"go error encountered during http request": {
			reg: mockRSA("error.localhost/", pem),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "error message")
			},
		},
		"job successfully registered with broker service": {
			reg: mockRSA("created.localhost/", pem),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.reg.PostJWT()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
