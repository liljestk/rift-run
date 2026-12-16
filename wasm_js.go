//go:build js && wasm

// Thin syscall/js bridge exposing the pure-Go 10-player p2pHub to a browser Web Worker.
package main

import (
	"encoding/json"
	"syscall/js"
)

var wasmHub *p2pHub

func persist(_ string, p, _ Profile) (Profile, error) {
	return p, nil
}

func wasmInit(_ js.Value, args []js.Value) any {
	seed := uint64(1)
	if len(args) > 0 {
		seed = uint64(args[0].Int())
	}
	wasmHub = newP2PHub(seed)
	return true
}

func wasmCatalog(_ js.Value, _ []js.Value) any {
	raw, err := json.Marshal(tools)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func wasmAddPeer(_ js.Value, args []js.Value) any {
	if wasmHub == nil || len(args) < 2 {
		return `{"ok":false,"error":"hub not initialized"}`
	}
	err := wasmHub.addPeer(args[0].String(), args[1].String())
	if err != nil {
		raw, _ := json.Marshal(map[string]any{"ok": false, "error": err.Error()})
		return string(raw)
	}
	return `{"ok":true}`
}

func wasmRemovePeer(_ js.Value, args []js.Value) any {
	if wasmHub != nil && len(args) >= 1 {
		wasmHub.removePeer(args[0].String())
	}
	return nil
}

func wasmInput(_ js.Value, args []js.Value) any {
	if wasmHub == nil || len(args) < 2 {
		return nil
	}
	var in Input
	if json.Unmarshal([]byte(args[1].String()), &in) == nil {
		wasmHub.submit(args[0].String(), in)
	}
	return nil
}

func wasmStep(_ js.Value, _ []js.Value) any {
	if wasmHub == nil {
		return ""
	}
	frames := wasmHub.step()
	if len(frames) == 0 {
		return ""
	}
	out := make(map[string]string, len(frames))
	for id, raw := range frames {
		out[id] = string(raw)
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func main() {
	api := js.Global().Get("Object").New()
	api.Set("init", js.FuncOf(wasmInit))
	api.Set("catalog", js.FuncOf(wasmCatalog))
	api.Set("addPeer", js.FuncOf(wasmAddPeer))
	api.Set("removePeer", js.FuncOf(wasmRemovePeer))
	api.Set("input", js.FuncOf(wasmInput))
	api.Set("step", js.FuncOf(wasmStep))
	js.Global().Set("__riftWasm", api)
	select {}
}
