package gitlabjwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
)

func TestClaims_verifyExpiresAt(t *testing.T) {
	now := time.Now()

	tests := map[string]jwtTest{
		"no delay defined": {
			claims: Claims{
				OverrideClaims: OverrideClaims{
					ExpiresAt: &jwt.NumericDate{
						Time: now.Add(1 * time.Hour),
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"delayed defined and encountered": {
			claims: Claims{
				OverrideClaims: OverrideClaims{
					ExpiresAt: &jwt.NumericDate{
						Time: now.Add(10 * time.Minute),
					},
				},
			},
			expDelay: 20 * time.Minute,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"expired token": {
			claims: Claims{
				OverrideClaims: OverrideClaims{
					ExpiresAt: &jwt.NumericDate{
						Time: time.Unix(100000, 0),
					},
				},
			},
			expDelay: 20 * time.Minute,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.claims.verifyExpiresAt(now, tt.expDelay)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestClaims_verifyNotBefore(t *testing.T) {
	now := time.Now()

	tests := map[string]jwtTest{
		"nbf not defined": {
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "missing not valid before (nbf)")
			},
		},
		"nbf outside 30 second window": {
			claims: Claims{
				OverrideClaims: OverrideClaims{
					NotBefore: &jwt.NumericDate{
						Time: now.Add(1 * time.Hour),
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
				if err != nil {
					assert.Contains(t, err.Error(), "token used before issued by")
				}
			},
		},
		"nbf inside 30 second window": {
			claims: Claims{
				OverrideClaims: OverrideClaims{
					NotBefore: &jwt.NumericDate{
						Time: now.Add(10 * time.Second),
					},
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.claims.verifyNotBefore(now)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestClaims_verifySubject(t *testing.T) {
	tests := map[string]jwtTest{
		"no subject in claims": {
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "missing subject (sub)")
			},
		},
		"subject conflicts with id": {
			claims: Claims{
				JobID: "111",
				OverrideClaims: OverrideClaims{
					Subject: "job_{id}",
				},
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "subject (sub) conflicts with JobID")
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.claims.verifySubject()

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func TestClaims_verifyJobID(t *testing.T) {
	tests := map[string]jwtTest{
		"no id in claims": {
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "missing Job ID (job_id)")
			},
		},
		"stolen jwt": {
			jobID: "123",
			claims: Claims{
				JobID: "456",
			},
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "stolen JWT detected")
			},
		},
		"valid id": {
			jobID: "10001",
			claims: Claims{
				JobID: "10001",
			},
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.claims.verifyJobID(tt.jobID)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
