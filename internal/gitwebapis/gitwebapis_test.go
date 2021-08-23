package gitwebapis

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"

	"gitlab.com/ecp-ci/jacamar-ci/test/mocks/mock_gitwebapis"
)

type webTest struct {
	tarURL  string
	method  string
	headers map[string]string
	v       interface{}
	body    io.Reader

	mockClient httpClient

	assertError     func(*testing.T, error)
	assertInterface func(*testing.T, interface{})
	assertResponse  func(*testing.T, *http.Response)
}

// https://groups.google.com/g/golang-nuts/c/J-Y4LtdGNSw?pli=1
type ClosingBuffer struct {
	*bytes.Buffer
}

func (cb *ClosingBuffer) Close() error {
	return nil
}

func TestDefaultClient(t *testing.T) {
	t.Run("enforce default client type", func(t *testing.T) {
		got := DefaultClient()
		assert.IsType(t, clientManager{}, got)
	})
	t.Run("10 second default timeout", func(t *testing.T) {
		// time.Duration is not a valid constant.
		assert.Equal(t, 10*time.Second, defaultTimeout)
	})
}

func createMockClient(
	ctrl *gomock.Controller,
	respTxt string,
	statusTxt string,
	statusCode int,
) httpClient {
	m := mock_gitwebapis.NewMockhttpClient(ctrl)
	m.EXPECT().Do(gomock.Any()).Return(&http.Response{
		Status:     statusTxt,
		StatusCode: statusCode,
		Body:       &ClosingBuffer{bytes.NewBufferString(respTxt)}},
		nil).Times(1)
	return m
}

func Test_clientManager_PostBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	reqErr := mock_gitwebapis.NewMockhttpClient(ctrl)
	reqErr.EXPECT().Do(gomock.Any()).Return(nil, errors.New("error message"))

	tests := map[string]webTest{
		"successfully created (201)": {
			tarURL:     "https://example.com",
			body:       nil,
			mockClient: createMockClient(ctrl, "", "201 Created", http.StatusCreated),
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"request error": {
			tarURL:     "https://example.com",
			body:       nil,
			mockClient: reqErr,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to complete http request: error message")
			},
		},
		"bad request (400)": {
			tarURL:     "https://example.com",
			body:       nil,
			mockClient: createMockClient(ctrl, `{"error":"400 Bad Request"}`, "400 Bad Request", http.StatusBadRequest),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid response (400) received from http request: {\"error\":\"400 Bad Request\"}")
			},
		},
		"server error (500), empty response": {
			tarURL:     "https://example.com",
			body:       nil,
			mockClient: createMockClient(ctrl, "", "500 Internal Server Error", http.StatusInternalServerError),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid response (500) received from http request")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := clientManager{
				web: tt.mockClient,
			}.PostBody(tt.tarURL, tt.headers, tt.body)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_clientManager_NoAuthGetJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	reqErr := mock_gitwebapis.NewMockhttpClient(ctrl)
	reqErr.EXPECT().Do(gomock.Any()).Return(nil, errors.New("error message"))

	var Test string

	tests := map[string]webTest{
		"request error": {
			tarURL:     "https://example.com",
			mockClient: reqErr,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "unable to complete http request: error message")
			},
		},
		"bad request (400)": {
			tarURL:     "https://example.com",
			mockClient: createMockClient(ctrl, `{"error":"400 Bad Request"}`, "400 Bad Request", http.StatusBadRequest),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid response (400) received from http request: {\"error\":\"400 Bad Request\"}")
			},
		},
		"server error (500), empty response": {
			tarURL:     "https://example.com",
			mockClient: createMockClient(ctrl, "", "500 Internal Server Error", http.StatusInternalServerError),
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "invalid response (500) received from http request")
			},
		},
		"successful string request": {
			tarURL:     "https://example.com",
			mockClient: createMockClient(ctrl, `"Hello, World!""`, "200 Successful", http.StatusOK),
			v:          &Test,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			assertInterface: func(t *testing.T, i interface{}) {
				assert.IsType(t, &Test, i)
				assert.Equal(t, "Hello, World!", *i.(*string))
			},
		},
		"bad json response": {
			tarURL:     "https://example.com",
			mockClient: createMockClient(ctrl, `"Invalid`, "200 Successful", http.StatusOK),
			v:          &Test,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "failed decode response, unexpected EOF")
			},
		},
		"nil interface": {
			tarURL:     "https://example.com",
			mockClient: createMockClient(ctrl, `"Hello, World!"`, "200 Successful", http.StatusOK),
			v:          nil,
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "failed decode response, json: Unmarshal(nil)")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := clientManager{
				web: tt.mockClient,
			}.NoAuthGetJSON(tt.tarURL, tt.v)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
			if tt.assertInterface != nil {
				tt.assertInterface(t, tt.v)
			}
		})
	}

	t.Run("successful request with header", func(t *testing.T) {
		err := clientManager{
			web: createMockClient(ctrl, `"Hello, World!""`, "200 Successful", http.StatusOK),
		}.GetJSON(
			"https://example.com",
			map[string]string{
				"HELLO": "WORLD",
				"TEST":  "TEST",
			},
			&Test,
		)

		assert.NoError(t, err)
	})
}

func Test_clientManager_makeRequest(t *testing.T) {
	t.Run("NewRequest errors observed", func(t *testing.T) {
		cm := clientManager{
			web: &http.Client{Timeout: defaultTimeout},
		}
		_, err := cm.makeRequest(nil, "", "", map[string]string{}, nil)
		assert.EqualError(t, err, "unable to establish NewRequest: net/http: nil Context")
	})
}
