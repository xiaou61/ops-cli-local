package safety

import "testing"

func TestValidateExecutableRejectsPlaceholders(t *testing.T) {
	err := ValidateExecutable("ss -lntp | grep {{port}}")
	if err == nil {
		t.Fatal("ValidateExecutable() error = nil, want error")
	}
}

func TestValidateExecutableAllowsRenderedCommand(t *testing.T) {
	err := ValidateExecutable("ss -lntp | grep 8080")
	if err != nil {
		t.Fatalf("ValidateExecutable() error = %v", err)
	}
}
