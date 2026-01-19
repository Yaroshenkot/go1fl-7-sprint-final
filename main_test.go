package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	city := "moscow"
	totalCafes := len(cafeList[city])

	request := []struct {
		name     string
		count    int
		expected int
	}{
		{"count=0", 0, 0},
		{"count=1", 1, 1},
		{"count=2", 2, 2},
		{"count=100", 100, min(100, totalCafes)},
	}
	for _, reqCase := range request {
		t.Run("count="+strconv.Itoa(reqCase.count), func(t *testing.T) {
			url := "/cafe?city=" + city + "&count=" + strconv.Itoa(reqCase.count)
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)
			handler.ServeHTTP(response, req)
			require.Equal(t, http.StatusOK, response.Code)
			responseText := strings.TrimSpace(response.Body.String())

			if reqCase.expected == 0 {
				assert.Empty(t, responseText, "При count=0 должен бытьпустой ответ")
			} else {
				cafes := strings.Split(responseText, ",")
				assert.Len(t, cafes, reqCase.expected, "при count=%d должно вернуться %d кафе", reqCase.count, reqCase.expected)
			}
		})
	}
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	//allCafes := cafeList[city]

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, reqCase := range requests {
		t.Run("search="+reqCase.search, func(t *testing.T) {
			url := "/cafe?city=" + city + "&search=" + reqCase.search
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code)

			responseText := strings.TrimSpace(response.Body.String())

			if reqCase.wantCount == 0 {
				assert.Empty(t, responseText, "При search=%s должен быть пустой ответ", reqCase.search)
			} else {
				cafes := strings.Split(responseText, ",")

				assert.Len(t, cafes, reqCase.wantCount, "при search=%s должно найтись %d кафе", reqCase.search, reqCase.wantCount)

				lowerSearch := strings.ToLower(reqCase.search)

				for _, cafe := range cafes {
					trimmedCafe := strings.TrimSpace(cafe)
					lowerCafe := strings.ToLower(trimmedCafe)
					//lowerSearch := strings.ToLower(tt.search)

					assert.True(t, strings.Contains(lowerCafe, lowerSearch), "кафе %s должно содержать подстроку %s", trimmedCafe, reqCase.search)
				}
			}
		})
	}
}
