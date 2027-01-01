package cli

import (
	"reflect"
	"testing"
)

func TestOptionsAreApplied(t *testing.T) {
	cases := []struct {
		name       string
		newOptions func(...Option) any
		option     Option
	}{
		{
			name:       "close/force",
			newOptions: func(o ...Option) any { return newCloseOptions(o...) },
			option:     WithForceClose(),
		},
		{
			name:       "read/size",
			newOptions: func(o ...Option) any { return newReadOptions(o...) },
			option:     WithReadSize(defaultReadSize + 1),
		},
		{
			name:       "send-input/requested-mode",
			newOptions: func(o ...Option) any { return newSendInputOptions(o...) },
			option:     WithRequestedMode("configuration"),
		},
		{
			name:       "send-input/input-handling",
			newOptions: func(o ...Option) any { return newSendInputOptions(o...) },
			option:     WithInputHandling(InputHandlingIgnore),
		},
		{
			name:       "send-input/retain-input",
			newOptions: func(o ...Option) any { return newSendInputOptions(o...) },
			option:     WithRetainInput(),
		},
		{
			name:       "send-input/retain-trailing-prompt",
			newOptions: func(o ...Option) any { return newSendInputOptions(o...) },
			option:     WithRetainTrailingPrompt(),
		},
		{
			name:       "send-inputs/requested-mode",
			newOptions: func(o ...Option) any { return newSendInputsOptions(o...) },
			option:     WithRequestedMode("configuration"),
		},
		{
			name:       "send-inputs/input-handling",
			newOptions: func(o ...Option) any { return newSendInputsOptions(o...) },
			option:     WithInputHandling(InputHandlingIgnore),
		},
		{
			name:       "send-inputs/retain-input",
			newOptions: func(o ...Option) any { return newSendInputsOptions(o...) },
			option:     WithRetainInput(),
		},
		{
			name:       "send-inputs/retain-trailing-prompt",
			newOptions: func(o ...Option) any { return newSendInputsOptions(o...) },
			option:     WithRetainTrailingPrompt(),
		},
		{
			name:       "send-inputs/stop-on-indicated-failure",
			newOptions: func(o ...Option) any { return newSendInputsOptions(o...) },
			option:     WithStopOnIndicatedFailure(),
		},
		{
			name:       "send-prompted-input/requested-mode",
			newOptions: func(o ...Option) any { return newSendPromptedInputOptions(o...) },
			option:     WithRequestedMode("configuration"),
		},
		{
			name:       "send-prompted-input/input-handling",
			newOptions: func(o ...Option) any { return newSendPromptedInputOptions(o...) },
			option:     WithInputHandling(InputHandlingIgnore),
		},
		{
			name:       "send-prompted-input/retain-trailing-prompt",
			newOptions: func(o ...Option) any { return newSendPromptedInputOptions(o...) },
			option:     WithRetainTrailingPrompt(),
		},
		{
			name:       "send-prompted-input/prompt-pattern",
			newOptions: func(o ...Option) any { return newSendPromptedInputOptions(o...) },
			option:     WithPromptPattern("(?i)password:"),
		},
		{
			name:       "send-prompted-input/abort-input",
			newOptions: func(o ...Option) any { return newSendPromptedInputOptions(o...) },
			option:     WithAbortInput("no"),
		},
		{
			name:       "send-prompted-input/hidden-input",
			newOptions: func(o ...Option) any { return newSendPromptedInputOptions(o...) },
			option:     WithHiddenInput(),
		},
		{
			name:       "read-callback/contains",
			newOptions: func(o ...Option) any { return NewReadCallback("test", nil, o...) },
			option:     WithContains("foo"),
		},
		{
			name:       "read-callback/contains-pattern",
			newOptions: func(o ...Option) any { return NewReadCallback("test", nil, o...) },
			option:     WithContainsPattern("fo+"),
		},
		{
			name:       "read-callback/not-contains",
			newOptions: func(o ...Option) any { return NewReadCallback("test", nil, o...) },
			option:     WithNotContains("bar"),
		},
		{
			name:       "read-callback/search-depth",
			newOptions: func(o ...Option) any { return NewReadCallback("test", nil, o...) },
			option:     WithSearchDepth(256),
		},
		{
			name:       "read-callback/once",
			newOptions: func(o ...Option) any { return NewReadCallback("test", nil, o...) },
			option:     WithOnce(),
		},
		{
			name:       "read-callback/completes",
			newOptions: func(o ...Option) any { return NewReadCallback("test", nil, o...) },
			option:     WithCompletes(),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if reflect.DeepEqual(c.newOptions(), c.newOptions(c.option)) {
				t.Fatalf("%s: option had no effect on the operation options", c.name)
			}
		})
	}
}
