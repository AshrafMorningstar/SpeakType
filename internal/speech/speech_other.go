//go:build !windows

package speech

import "fmt"

type NativeListener struct{}

func NewNativeListener() *NativeListener { return &NativeListener{} }
func (n *NativeListener) IsRunning() bool { return false }
func (n *NativeListener) Start(func(string, bool), func(string)) error {
	return fmt.Errorf("native offline speech engine is only available on Windows; use the Browser Neural Speech engine")
}
func (n *NativeListener) Stop() {}
