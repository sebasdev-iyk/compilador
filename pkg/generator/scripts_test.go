package generator

import (
	"strings"
	"testing"
)

func TestJSScriptsContainsCartFunctionality(t *testing.T) {
	if !strings.Contains(JSScripts, "addToCartButtons") {
		t.Error("Expected JavaScript to contain cart functionality")
	}

	if !strings.Contains(JSScripts, "cartItems") {
		t.Error("Expected JavaScript to contain cart items tracking")
	}
}

func TestJSScriptsContainsCategoryFiltering(t *testing.T) {
	if !strings.Contains(JSScripts, "categoryButtons") {
		t.Error("Expected JavaScript to contain category filtering functionality")
	}

	if !strings.Contains(JSScripts, "selectedCategory") {
		t.Error("Expected JavaScript to contain category selection logic")
	}
}

func TestJSScriptsContainsAuthenticationFunctionality(t *testing.T) {
	if !strings.Contains(JSScripts, "authBtn") {
		t.Error("Expected JavaScript to contain authentication button functionality")
	}

	if !strings.Contains(JSScripts, "loginModal") {
		t.Error("Expected JavaScript to contain login modal functionality")
	}

	if !strings.Contains(JSScripts, "registerModal") {
		t.Error("Expected JavaScript to contain register modal functionality")
	}
}

func TestJSScriptsContainsFormHandling(t *testing.T) {
	if !strings.Contains(JSScripts, "loginForm") {
		t.Error("Expected JavaScript to contain login form handling")
	}

	if !strings.Contains(JSScripts, "registerForm") {
		t.Error("Expected JavaScript to contain register form handling")
	}
}

func TestJSScriptsDOMContentLoaded(t *testing.T) {
	if !strings.Contains(JSScripts, "DOMContentLoaded") {
		t.Error("Expected JavaScript to contain DOMContentLoaded event listener")
	}
}