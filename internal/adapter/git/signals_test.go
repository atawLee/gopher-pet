package git

import "testing"

func TestTypeScriptSignals(t *testing.T) {
	files := []string{"src/index.ts"}
	ui := signals(files, "+import { useState } from 'react'\n-import { Controller } from '@nestjs/common'")
	api := signals(files, "+import { Controller } from '@nestjs/common'")
	if len(ui) != 1 || ui["react_vue_ui"] != 1 || len(api) != 1 || api["server_api"] != 1 {
		t.Fatal(ui, api)
	}
	if s := signals(files, "+const secret='do not store this text'"); len(s) != 0 {
		t.Fatal(s)
	}
}
