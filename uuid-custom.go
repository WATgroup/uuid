// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: Apache-2.0
// SPDX-FileContributor: Created by Jose Luis Tallon <jltallon@w-a-t.group>

package uuid

import (
	"crypto/sha1"
)

//* Custom UUIDs use variant "111", as per RFC4122 §4.1.1.

// NewCustom returns a custom *random* UUID, according to the information provided
func NewCustom(t byte) UUID {
	var u UUID
	randomBits(u[:])
	u.SetVersion(t & 0x0f)      // just in case ;)
	u[8] = (u[8] & 0x1f) | 0xE0 // Variant is 111 -- "future".. and OUR OWN (non-standard!)
	return u
}

// NewNameCustom creates a custom name-based UUID, according to the information provided
func NewNameCustom(t byte, name string) UUID {
	u := newFromHash(sha1.New(), Nil, name)
	u.SetVersion(t & 0x0f)
	u[8] = (u[8] & 0x1f) | 0xE0 // "custom" variant
	return u
}
