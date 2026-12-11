package capture

import "testing"

func TestIsPromptNoise_trustFolderCollapsed(t *testing.T) {
	t.Parallel()
	if !IsPromptNoise("1.Yes,Itrustthisfolder") {
		t.Fatal("expected noise")
	}
	if IsPromptNoise("what is 2+2") {
		t.Fatal("normal prompt should pass")
	}
}
