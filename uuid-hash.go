// SPDX-FileCopyrightText: © 2017 Armador Technologies, S.L.
// SPDX-FileCopyrightText: © 2024 W-A-T EU Operations Oü
// SPDX-License-Identifier: Apache-2.0
// SPDX-FileContributor: Created by Jose Luis Tallon <jltallon@w-a-t.group>
/*
 * Loosely based upon code Copyright (C) 2013-2015
 * by Maxim Bublis <b@codemonkey.ru>, released under the MIT License
 */

package uuid

import (
	"crypto/md5"
	"crypto/sha1"
	"hash"
)

// NewV3 returns UUID based on MD5 hash of namespace UUID and name.
func NewV3(ns UUID, name string) UUID {
	u := newFromHash(md5.New(), ns, name)
	u.SetVersion(3)
	// 	u.SetVariant()
	u[8] = (u[8] & 0x3f) | 0x80 // Variant is 10

	return u
}

// NewV5 returns UUID based on SHA-1 hash of namespace UUID and name.
func NewV5(ns UUID, name string) UUID {
	u := newFromHash(sha1.New(), ns, name)
	u.SetVersion(5)
	u.SetVariant()
	return u
}

// Returns UUID based on hashing of namespace UUID and name.
func newFromHash(h hash.Hash, ns UUID, name string) UUID {
	u := UUID{}
	h.Write(ns[:])
	h.Write([]byte(name))
	copy(u[:], h.Sum(nil))

	return u
}
