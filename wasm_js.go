//go:build js && wasm

// Thin syscall/js bridge exposing the pure-Go 10-player p2pHub to a browser Web Worker.
// Arguments are type-checked because syscall/js panics on mismatched types, which
// would end the worker's runtime.
package main

import (
	"encoding/json"
	"log"
	"math"
	"syscall/js"
)

var wasmHub *p2pHub

func jsString(args []js.Value, i int) (string, bool) {
	if i >= len(args) || args[i].Type() != js.TypeString {
		return "", false
	}
	return args[i].String(), true
}

func wasmInit(_ js.Value, args []js.Value) any {
	seed := uint64(1)
	if len(args) > 0 && args[0].Type() == js.TypeNumber {
		// Float keeps all 53 integer bits of Date.now() on wasm32.
		if v := args[0].Float(); v >= 0 && v < math.MaxUint64 {
			seed = uint64(v)
		}
	}
	wasmHub = newP2PHub(seed)
	return true
}

func wasmCatalog(_ js.Value, _ []js.Value) any {
	raw, err := json.Marshal(gameCatalog())
	if err != nil {
		log.Print("catalog: ", err)
		return `{}`
	}
	return string(raw)
}

func wasmAddPeer(_ js.Value, args []js.Value) any {
	id, okID := jsString(args, 0)
	name, okName := jsString(args, 1)
	if wasmHub == nil || !okID || !okName {
		return `{"ok":false,"error":"hub not initialized or invalid peer"}`
	}
	if err := wasmHub.addPeer(id, name); err != nil {
		raw, merr := json.Marshal(map[string]any{"ok": false, "error": err.Error()})
		if merr != nil {
			log.Print("addPeer: ", merr)
			return `{"ok":false,"error":"peer rejected"}`
		}
		return string(raw)
	}
	return `{"ok":true}`
}

func wasmRemovePeer(_ js.Value, args []js.Value) any {
	if id, ok := jsString(args, 0); wasmHub != nil && ok {
		wasmHub.removePeer(id)
	}
	return nil
}

func wasmInput(_ js.Value, args []js.Value) any {
	id, okID := jsString(args, 0)
	raw, okRaw := jsString(args, 1)
	if wasmHub == nil || !okID || !okRaw {
		return false
	}
	in, err := decodeCommand([]byte(raw))
	if err != nil {
		log.Print("rejected P2P command from ", id, ": ", err)
		return false
	}
	wasmHub.submit(id, in)
	return true
}

func wasmStep(_ js.Value, _ []js.Value) any {
	if wasmHub == nil {
		return ""
	}
	frames := wasmHub.step()
	if len(frames) == 0 {
		return ""
	}
	encoded, err := json.Marshal(frames)
	if err != nil {
		log.Print("encoding P2P frames: ", err)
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
