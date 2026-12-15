// Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package features_test

import (
	_ "tango/features"
	"testing"
	_ "unsafe"
)

//go:linkname getTangoFeatures tango/features.getTangoFeatures
func getTangoFeatures() interface{}

func TestGetTangoFeaturesLinkname(t *testing.T) {
	instance := getTangoFeatures()
	if instance == nil {
		t.Fatal("getTangoFeatures returned nil")
	}

	type tangoFeatures interface {
		Version() string
		BVersion() string
		AllFeatures() map[string]interface{}
	}
	tf, ok := instance.(tangoFeatures)
	if !ok {
		t.Fatalf("getTangoFeatures() returned %T, does not implement tangoFeatures", instance)
	}
	if len(tf.AllFeatures()) == 0 {
		t.Fatal("AllFeatures returned empty map")
	}
}
