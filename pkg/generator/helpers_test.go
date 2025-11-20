package generator

import (
	"testing"
)

func TestMergeCSS(t *testing.T) {
	css1 := ".test1 { color: red; }"
	css2 := ".test2 { color: blue; }"
	expected := ".test1 { color: red; }.test2 { color: blue; }"
	
	result := MergeCSS(css1, css2)
	
	if result != expected {
		t.Errorf("Expected merged CSS to be '%s', got '%s'", expected, result)
	}
}

func TestMergeCSSEmpty(t *testing.T) {
	result := MergeCSS()
	
	if result != "" {
		t.Errorf("Expected empty CSS merge result, got '%s'", result)
	}
}

func TestMergeCSSSingle(t *testing.T) {
	css := ".test { color: red; }"
	result := MergeCSS(css)
	
	if result != css {
		t.Errorf("Expected single CSS merge to return original, got '%s'", result)
	}
}

func TestMergeJS(t *testing.T) {
	js1 := "console.log('test1');"
	js2 := "console.log('test2');"
	expected := "console.log('test1');console.log('test2');"
	
	result := MergeJS(js1, js2)
	
	if result != expected {
		t.Errorf("Expected merged JS to be '%s', got '%s'", expected, result)
	}
}

func TestMergeJSEmpty(t *testing.T) {
	result := MergeJS()
	
	if result != "" {
		t.Errorf("Expected empty JS merge result, got '%s'", result)
	}
}

func TestMergeJSSingle(t *testing.T) {
	js := "console.log('test');"
	result := MergeJS(js)
	
	if result != js {
		t.Errorf("Expected single JS merge to return original, got '%s'", result)
	}
}

func TestMergeCSSMultiple(t *testing.T) {
	css1 := ".test1 { color: red; }"
	css2 := ".test2 { color: blue; }"
	css3 := ".test3 { color: green; }"
	expected := ".test1 { color: red; }.test2 { color: blue; }.test3 { color: green; }"
	
	result := MergeCSS(css1, css2, css3)
	
	if result != expected {
		t.Errorf("Expected merged CSS to be '%s', got '%s'", expected, result)
	}
}