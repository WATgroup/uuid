// SPDX-FileCopyrightText: © 2017 Armador Technologies, S.L.
// SPDX-FileCopyrightText: © 2024,2025 W-A-T EU Operations Oü
// SPDX-License-Identifier: Apache-2.0
// SPDX-FileContributor: Created by Jose Luis Tallon <jltallon@w-a-t.group>
/*
 * Loosely based upon code Copyright (C) 2013-2015
 * by Maxim Bublis <b@codemonkey.ru>, released under the MIT License
 */

package uuid

import (
	"crypto/rand"
)

// The quality of the UUIDs depends directly on crypto/rand
// From Wikipedia (on UUIDs):
// "Randomly generated UUIDs have 122 random bits.  One's annual risk of being
//  hit by a meteorite is estimated to be one chance in 17 billion, that
//  means the probability is about 0.00000000006 (6 × 10−11),
//  equivalent to the odds of creating a few tens of trillions of UUIDs in a
//  year and having one duplicate."

// NewV4 returns random generated UUID.
func NewV4() UUID {
	var u UUID
	randomBits(u[:])
	u.SetVersion(4)
	u.SetVariant()
	// u[8] = (u[8] & 0x3f) | 0x80 // Variant is 10

	return u
}

// NewRandom returns a Random (Version 4) UUID.
func NewRandom() UUID {
	var u UUID
	randomBits(u[:])
	u.SetVersion(4)
	u.SetVariant()
	// u[8] = (u[8] & 0x3f) | 0x80 // Variant is 10
	return u
}

// randomBits completely fills slice b with random data.
func randomBits(b []byte) {
	rand.Read(b)
}
