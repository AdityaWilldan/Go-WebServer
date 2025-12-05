package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	// "github.com/go-deepseek/deepseek/request"
	// "github.com/go-deepseek/deepseek/response"
	// // "github.com/chromedp/cdproto/target"
	// "github.com/go-deepseek/deepseek/response"
)

func TestHellohandler(t *testing.T) {
	type args struct {
		w http.ResponseWriter
		r *http.Request
	}
	tests := []struct {
		name string
		want string
	}{
		// TODO: Add test cases.
		{
			name: "Print Hello World",
			want: "Hello, World!",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://localhost/hello", nil)
			recorder := httptest.NewRecorder()
			Hellohandler(recorder, request)

			response := recorder.Result()
			body, _ := io.ReadAll(response.Body)
			bodyString := string(body)

			if !reflect.DeepEqual(bodyString, tt.want) {
				t.Errorf("respnse = %v, want %v", bodyString, tt.want)
			}
		})
	}
}
func TestHaihandler(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		// TODO: Add test cases.
		{
			name: "Print Hai",
			want: "ini endpoint hai",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://localhost/hai", nil)
			recorder := httptest.NewRecorder()
			Haihandler(recorder, request)

			response := recorder.Result()
			body, _ := io.ReadAll(response.Body)
			bodyString := string(body)

			if !reflect.DeepEqual(bodyString, tt.want) {
				t.Errorf("respnse = %v, want %v", bodyString, tt.want)
			}
		})
	}
}

func TestRequesthandler(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string
		want   string
	}{

		{
			name:   "GET/request",
			method: http.MethodGet,
			target: "/request",
			want:   "GET/request",
		},
		{
			name:   "POST/request",
			method: http.MethodPost,
			target: "/request",
			want:   "POST/request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.target, nil)
			rec := httptest.NewRecorder()
			Requesthandler(rec, req)
			got := rec.Body.String()
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

}

func TestSayhellohandler(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "success return response with name",
			args: args{
				name: "wildan",
			},
			want: "hello wildan",
		},
		{
			name: "succses return response without name",
			args: args{
				name: "",
			},
			want: "hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("http://localhost/sayhello?name=%s", tt.args.name), nil)
			recorder := httptest.NewRecorder()
			SayHellohandler(recorder, request)

			response := recorder.Result()
			body, _ := io.ReadAll(response.Body)
			bodyString := string(body)

			if !reflect.DeepEqual(bodyString, tt.want) {
				t.Errorf("response = %v, want %v", bodyString, tt.want)
			}
		})
	}
}

func TestMultipleParameterhandler(t *testing.T) {
	type args struct {
		firstName string
		lastName  string
	}

	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "success return response with name",
			args: args{
				firstName: "wildan",
				lastName:  "aditia",
			},
			want: "Hello wildan aditia",
		},
		{
			name: "success return response without name",
			args: args{
				firstName: "",
				lastName:  "",
			},
			want: "Hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("http://localhost:8080/Multiple?first_name=%s&last_name=%s", tt.args.firstName, tt.args.lastName), nil)
			rec := httptest.NewRecorder()
			MultipleParameterhandler(rec, req)

			response := rec.Result()
			body, _ := io.ReadAll(response.Body)
			bodyString := string(body)

			if !reflect.DeepEqual(bodyString, tt.want) {
				t.Errorf("response = %v, want %v", bodyString, tt.want)
			}
		})
	}

}

func TestRequestHeaderhandler(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "set powered by",
			args: args{
				name: "wildan",
			},
			want: "wildan",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/requestheader", nil)
			req.Header.Add(X_POWERED_BY, tt.args.name)
			rec := httptest.NewRecorder()
			RequestHeaderHandler(rec, req)

			response := rec.Result()
			poweredBy := response.Header.Get(X_POWERED_BY)
			if !reflect.DeepEqual(poweredBy, tt.want) {
				t.Errorf("poweredBy = %v, want %v", poweredBy, tt.want)
			}
		})
	}

}

func TestFromPostHandler(t *testing.T) {
	type args struct {
		firstName string
		lastName  string
	}

	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "set form post parameter",
			args: args{
				firstName: "wildan",
				lastName:  "aditia",
			},
			want: "wildan aditia",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestBody := strings.NewReader(fmt.Sprintf("first_name=%s&last_name=%s", tt.args.firstName, tt.args.lastName))
			req := httptest.NewRequest(http.MethodPost, "http://localhost/say", requestBody)
			req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			FromPostHandler(rec, req)

			response := rec.Result()
			body, _ := io.ReadAll(response.Body)
			BodyString := string(body)

			if !reflect.DeepEqual(BodyString, tt.want) {
				t.Errorf("BodyString = %v, want = %v", BodyString, tt.want)
			}
		})
	}

}

// func TestFormPostHandler(t *testing.T) {
// 	type args struct {
// 		firstName string
// 		lastName  string
// 	}
// 	tests := []struct {
// 		name string
// 		args args
// 		want string
// 	}{
// 		{
// 			name: "set form post param",
// 			args: args{
// 				firstName: "ihsan",
// 				lastName:  "arif",
// 			},
// 			want: "ihsan arif",
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			requestBody := strings.NewReader(fmt.Sprintf("first_name=%s&last_name=%s", tt.args.firstName, tt.args.lastName))
// 			request := httptest.NewRequest(http.MethodPost, "http://localhost/say", requestBody)
// 			request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
// 			recorder := httptest.NewRecorder()
// 			FormPostHandler(recorder, request)

// 			response := recorder.Result()
// 			body, _ := io.ReadAll(response.Body)
// 			bodyString := string(body)

// 			if !reflect.DeepEqual(bodyString, tt.want) {
// 				t.Errorf("bodyString = %v, want %v", bodyString, tt.want)
// 			}
// 		})
// 	}
// }
