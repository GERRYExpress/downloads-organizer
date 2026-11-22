package model_test

import (
	"downloads-organizer/model"
	"testing"
)

const nonSpecialName = "MyNewFile"
const specialName = "my-Special.new.file"

func TestNameToFile(t *testing.T) {
	t.Run("Non-special string name", func(t *testing.T) {
		file := model.NewFile(nonSpecialName, ".exe")
		want := file
		got := model.NameToFile(nonSpecialName + ".exe")

		if want != got {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
	t.Run("Special string name", func(t *testing.T) {
		file := model.NewFile(specialName, ".xlsx")
		want := file
		got := model.NameToFile(specialName + ".xlsx")

		if want != got {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}
