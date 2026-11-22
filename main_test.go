package main

import (
	"downloads-organizer/model"
	"testing"
)

const nonSpecialName = "MyNewFile"
const specialName = "my-Special.new.file"

func TestConvertToType(t *testing.T) {
	t.Run("Non-special string name", func(t *testing.T) {
		want := model.NewFile(nonSpecialName, ".exe")
		got := ConvertToType(nonSpecialName + ".exe")

		if want != got {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
	t.Run("Special string name", func(t *testing.T) {
		want := model.NewFile(specialName, ".xlsx")
		got := ConvertToType(specialName + ".xlsx")

		if want != got {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}
