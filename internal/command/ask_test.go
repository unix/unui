package command

import "testing"

func TestAskLimitDefaultAndBounds(t *testing.T) {
	command := (&app{}).askCommand()
	flag := command.Flags().Lookup("limit")
	if flag == nil {
		t.Fatal("expected --limit flag")
	}
	if flag.DefValue != "4" {
		t.Fatalf("unexpected --limit default: %q", flag.DefValue)
	}

	for _, value := range []string{"1", "5"} {
		if err := flag.Value.Set(value); err != nil {
			t.Fatalf("set --limit=%s: %v", value, err)
		}
		if err := command.PreRunE(command, nil); err != nil {
			t.Fatalf("--limit=%s must be valid: %v", value, err)
		}
	}

	for _, value := range []string{"0", "6"} {
		if err := flag.Value.Set(value); err != nil {
			t.Fatalf("set --limit=%s: %v", value, err)
		}
		if err := command.PreRunE(command, nil); err == nil {
			t.Fatalf("--limit=%s must be invalid", value)
		}
	}
}
