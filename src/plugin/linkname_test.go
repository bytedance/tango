// Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (linux && cgo) || (darwin && cgo) || (freebsd && cgo)

package plugin_test

import (
	_ "plugin"
	"sync"
	"testing"
	_ "unsafe"
)

//go:linkname pluginsMu plugin.pluginsMu
var pluginsMu sync.Mutex

func TestPluginsMuLinkname(t *testing.T) {
	pluginsMu.Lock()
	if pluginsMu.TryLock() {
		t.Fatal("pluginsMu.TryLock succeeded while lock was held")
	}
	pluginsMu.Unlock()
}
