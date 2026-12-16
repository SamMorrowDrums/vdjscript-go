package vdjscript

import (
	"context"
	"errors"
	"fmt"
)

// Setting reads one option through Network Control. Option names and values
// are installation-dependent; the client does not infer a value's type.
func (c *NetworkControl) Setting(ctx context.Context, name string) (string, error) {
	script, err := settingScript(name)
	if err != nil {
		return "", err
	}
	return c.Query(ctx, script)
}

// SetSetting writes an option and checks the value read back. Supply the
// plugin's expected readback (which may differ from the input token). A
// verification error does not imply the old value was preserved.
func (c *NetworkControl) SetSetting(ctx context.Context, name string, value Argument, expected string) error {
	script, err := settingScript(name)
	if err != nil {
		return err
	}
	if value.script == "" {
		return errors.New("vdjscript: setting value is required")
	}
	accepted, err := c.Execute(ctx, script+" "+value.script)
	if err != nil {
		return fmt.Errorf("vdjscript: setting %q write: %w", name, err)
	}
	if !accepted {
		return fmt.Errorf("vdjscript: setting %q write returned false", name)
	}
	got, err := c.Query(ctx, script)
	if err != nil {
		return fmt.Errorf("vdjscript: setting %q verification: %w", name, err)
	}
	if got != expected {
		return fmt.Errorf("vdjscript: setting %q readback did not match the expected value", name)
	}
	return nil
}

func settingScript(name string) (string, error) {
	if name == "" {
		return "", errors.New("vdjscript: setting name is required")
	}
	arg, err := Text(name)
	if err != nil {
		return "", err
	}
	return "setting " + arg.script, nil
}
