// SPDX-FileCopyrightText: © 2024- W-A-T EU Operations Oü
// SPDX-License-Identifier: Apache-2.0
// SPDX-FileContributor: Created by Jose Luis Tallon <jltallon@w-a-t.group>

package uuid

import (
	"testing"
)

func TestNewV7(t *testing.T) {
	u := NewV7()

	if u.Version() != 7 {
		t.Errorf("UUIDv7 generated with incorrect version: %d", u.Version())
	}

	if u.Variant() != VariantRFC4122 {
		t.Errorf("UUIDv7 generated with incorrect variant: %d", u.Variant())
	}
}
