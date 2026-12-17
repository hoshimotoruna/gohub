package sms

import "testing"

func TestDefaultSMSDoesNotSendWithoutDriver(t *testing.T) {
	if NewSMS().Send("15500000000", Message{Content: "test"}) {
		t.Fatal("default SMS must not report delivery without a configured driver")
	}
}
