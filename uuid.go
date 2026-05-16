// SPDX-FileCopyrightText: © 2017 Armador Technologies, S.L.
// SPDX-FileCopyrightText: © 2024 W-A-T EU Operations Oü
// SPDX-License-Identifier: Apache-2.0
// SPDX-FileContributor: Created by Jose Luis Tallon <jltallon@w-a-t.group>

/** simple-uuid
 * Loosely based upon code Copyright (C) 2013-2015
 * by Maxim Bublis <b@codemonkey.ru>, released under the MIT License
 */

//revive:disable:package-comments
//revive:disable:exported

// Package (Simple) UUID provides a simple and fast implementation of UUID primitives
// specifically, we use a [16]byte fixed-size representation instead of a byte slice
package uuid

// A UUID is a Universally-Unique IDentifier
type UUID [16]byte

// The nil UUID is special form of UUID that is specified to have all 128 bits set to zero.
var Nil = UUID{}

// The Max UUID is special form of UUID that is specified to have all 128 bits set to 1.
var Max = UUID{
	0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF,
	0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF,
}

// UUID layout variants.
const (
	VariantUnknown int32 = iota - 1
	VariantNCS
	VariantRFC4122
	VariantMicrosoft
	VariantFuture
)

// Used in string method conversion
const dash byte = '-'

// Predefined namespace UUIDs.
var (
	NamespaceDNS, _  = FromString("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	NamespaceURL, _  = FromString("6ba7b811-9dad-11d1-80b4-00c04fd430c8")
	NamespaceOID, _  = FromString("6ba7b812-9dad-11d1-80b4-00c04fd430c8")
	NamespaceX500, _ = FromString("6ba7b814-9dad-11d1-80b4-00c04fd430c8")
)

// Version returns algorithm version used to generate UUID.
func (u UUID) Version() byte {
	return byte(u[6] >> 4)
}

// Variant returns UUID layout variant.
func (u UUID) Variant() int32 {
	switch {
	case (u[8] & 0x80) == 0x00:
		return VariantNCS
	case (u[8]&0xc0)|0x80 == 0x80:
		return VariantRFC4122
	case (u[8] & 0xE0) == 0xc0:
		return VariantMicrosoft
	case 0xe0 == (u[8] & 0xe0):
		return VariantFuture
	}
	return VariantUnknown
}

// Bytes returns bytes slice representation of UUID.
func (u UUID) Bytes() []byte {
	return u[:]
}

// Returns canonical string representation of UUID:
// xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx.
func (u UUID) String() string {
	return toString(&u)
}

// URN returns the RFC 2141 URN form of uuid,
// urn:uuid:xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx,  or "" if uuid is invalid.
func (u *UUID) URN() string {
	var buf [36 + 9]byte
	copy(buf[0:], urnPrefix)
	copy(buf[9:], toString(u))
	return string(buf[:])
}

// SetVersion sets version bits.
func (u *UUID) SetVersion(v byte) {
	u[6] = (u[6] & 0x0f) | (v << 4)
}

// SetVariant sets variant bits as described in RFC 4122.
func (u *UUID) SetVariant() {
	u[8] = (u[8] & 0xbf) | 0x80
}
