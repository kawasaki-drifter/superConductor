//go:build darwin && cgo

// Package l23seal — L2.3 sealed-at-rest + crypto-shred, SE-wrapped DEK.
// docs/02 L2.3: SE-wrapped DEK; a software P-256 key with the right tag must be REFUSED.
// docs/00 §3: sealed under an SE-held key; destroying the key destroys the data (crypto-shred);
//             passive capture-response, total scope under one key.
//
// This build proves the seal MECHANISM on real Enclave hardware using an EPHEMERAL SE wrapping key
// (in-process, no keychain persistence) so it needs NO entitlement / provisioning profile — the same
// path the ephemeral non-extractability proof used. Persistence across a reboot is the separate
// provisioning-profile follow-on; the SECURITY PROPERTY (wrap to SE pubkey, unwrap only via the
// non-extractable SE privkey, refuse a software key, refuse a tampered blob) is proven here.
package seal

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>

#define SC_ALGO kSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA256AESGCM

// Create an EPHEMERAL Secure-Enclave P-256 key (isPermanent=false -> no keychain, no entitlement).
// Returns the SecKeyRef (caller releases) or NULL on failure.
static SecKeyRef l23_ephemeral_se_key(void) {
    CFErrorRef acErr = NULL;
    SecAccessControlRef ac = SecAccessControlCreateWithFlags(kCFAllocatorDefault,
        kSecAttrAccessibleWhenUnlockedThisDeviceOnly, kSecAccessControlPrivateKeyUsage, &acErr);
    if (ac == NULL) { if (acErr) CFRelease(acErr); return NULL; }
    const void* pkKeys[] = { kSecAttrIsPermanent, kSecAttrAccessControl };
    const void* pkVals[] = { kCFBooleanFalse, ac };
    CFDictionaryRef priv = CFDictionaryCreate(kCFAllocatorDefault, pkKeys, pkVals, 2,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    int bits = 256;
    CFNumberRef sizeNum = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &bits);
    const void* keys[] = { kSecAttrKeyType, kSecAttrKeySizeInBits, kSecAttrTokenID, kSecPrivateKeyAttrs };
    const void* vals[] = { kSecAttrKeyTypeECSECPrimeRandom, sizeNum, kSecAttrTokenIDSecureEnclave, priv };
    CFDictionaryRef attrs = CFDictionaryCreate(kCFAllocatorDefault, keys, vals, 4,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    CFErrorRef e = NULL;
    SecKeyRef k = SecKeyCreateRandomKey(attrs, &e);
    if (e) CFRelease(e);
    CFRelease(attrs); CFRelease(sizeNum); CFRelease(priv); CFRelease(ac);
    return k; // NULL on failure
}

// Create an EPHEMERAL SOFTWARE P-256 key (NOT in the Enclave) — the v1 impostor L2.3 must refuse.
static SecKeyRef l23_ephemeral_software_key(void) {
    const void* pkKeys[] = { kSecAttrIsPermanent };
    const void* pkVals[] = { kCFBooleanFalse };
    CFDictionaryRef priv = CFDictionaryCreate(kCFAllocatorDefault, pkKeys, pkVals, 1,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    int bits = 256;
    CFNumberRef sizeNum = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &bits);
    // NOTE: no kSecAttrTokenID -> software key.
    const void* keys[] = { kSecAttrKeyType, kSecAttrKeySizeInBits, kSecPrivateKeyAttrs };
    const void* vals[] = { kSecAttrKeyTypeECSECPrimeRandom, sizeNum, priv };
    CFDictionaryRef attrs = CFDictionaryCreate(kCFAllocatorDefault, keys, vals, 3,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    CFErrorRef e = NULL;
    SecKeyRef k = SecKeyCreateRandomKey(attrs, &e);
    if (e) CFRelease(e);
    CFRelease(attrs); CFRelease(sizeNum); CFRelease(priv);
    return k;
}

// Report whether a key lives in the Secure Enclave (kSecAttrTokenID == ...SecureEnclave).
// Returns 1 = SE-resident, 0 = software, negative on error. This is the REFUSE discriminator:
// L2.3 must reject a wrapping key that is not SE-resident.
static int l23_is_se_resident(SecKeyRef k) {
    if (k == NULL) return -1;
    CFDictionaryRef a = SecKeyCopyAttributes(k);
    if (a == NULL) return -2;
    int res = 0;
    CFTypeRef tok = CFDictionaryGetValue(a, kSecAttrTokenID);
    if (tok != NULL && CFGetTypeID(tok) == CFStringGetTypeID()
        && CFStringCompare((CFStringRef)tok, kSecAttrTokenIDSecureEnclave, 0) == kCFCompareEqualTo) {
        res = 1;
    }
    CFRelease(a);
    return res;
}

// Wrap dek with key's public part (ECIES). out malloc'd. 0 on success.
static int l23_wrap(SecKeyRef priv, const void* dek, int dek_len, void** out, int* out_len) {
    SecKeyRef pub = SecKeyCopyPublicKey(priv);
    if (pub == NULL) return -1;
    CFDataRef plain = CFDataCreate(kCFAllocatorDefault, (const UInt8*)dek, dek_len);
    CFErrorRef err = NULL;
    CFDataRef ct = SecKeyCreateEncryptedData(pub, SC_ALGO, plain, &err);
    CFRelease(plain); CFRelease(pub);
    if (ct == NULL) { if (err) CFRelease(err); return -2; }
    CFIndex n = CFDataGetLength(ct);
    void* buf = malloc(n); memcpy(buf, CFDataGetBytePtr(ct), n);
    *out = buf; *out_len = (int)n; CFRelease(ct);
    return 0;
}

// Unwrap wrapped with key's private part. out malloc'd. 0 on success, -2 on decrypt failure (tamper).
static int l23_unwrap(SecKeyRef priv, const void* wrapped, int wrapped_len, void** out, int* out_len) {
    CFDataRef ct = CFDataCreate(kCFAllocatorDefault, (const UInt8*)wrapped, wrapped_len);
    CFErrorRef err = NULL;
    CFDataRef pt = SecKeyCreateDecryptedData(priv, SC_ALGO, ct, &err);
    CFRelease(ct);
    if (pt == NULL) { if (err) CFRelease(err); return -2; }
    CFIndex n = CFDataGetLength(pt);
    void* buf = malloc(n); memcpy(buf, CFDataGetBytePtr(pt), n);
    *out = buf; *out_len = (int)n; CFRelease(pt);
    return 0;
}

static void l23_release(SecKeyRef k){ if(k) CFRelease(k); }
static int l23_isnull(SecKeyRef k){ return k==NULL ? 1 : 0; }
*/
import "C"

import (
	"errors"
	"unsafe"
)

// ErrNotSEResident is the L2.3 refusal: a wrapping key that is not Secure-Enclave-resident
// (e.g. the v1 software P-256 impostor) must be REFUSED, never accepted and logged as SE.
var ErrNotSEResident = errors.New("l23seal: wrapping key is not Secure-Enclave-resident — REFUSED")

// ErrUnsealTamper is returned when unwrap fails: a tampered/foreign sealed blob does not decrypt,
// so the store fails closed rather than degrading to open.
var ErrUnsealTamper = errors.New("l23seal: sealed blob failed to unwrap — REFUSED (fail closed)")

type EphemeralKey struct{ k C.SecKeyRef }

func NewSEKey() (*EphemeralKey, error) {
	k := C.l23_ephemeral_se_key()
	if C.l23_isnull(k) == 1 {
		return nil, errors.New("l23seal: SE unavailable (unsigned/unentitled/non-Apple-Silicon)")
	}
	return &EphemeralKey{k}, nil
}
func NewSoftwareKey() (*EphemeralKey, error) {
	k := C.l23_ephemeral_software_key()
	if C.l23_isnull(k) == 1 {
		return nil, errors.New("l23seal: could not create software key")
	}
	return &EphemeralKey{k}, nil
}
func (e *EphemeralKey) Release() { C.l23_release(e.k) }

// SealDEK wraps dek under the given key, REFUSING if the key is not SE-resident (the L2.3 gate).
func SealDEK(e *EphemeralKey, dek []byte) ([]byte, error) {
	if C.l23_is_se_resident(e.k) != 1 {
		return nil, ErrNotSEResident
	}
	var out unsafe.Pointer
	var n C.int
	if C.l23_wrap(e.k, unsafe.Pointer(&dek[0]), C.int(len(dek)), &out, &n) != 0 {
		return nil, errors.New("l23seal: wrap failed")
	}
	defer C.free(out)
	return C.GoBytes(out, n), nil
}

// UnsealDEK unwraps; a tampered/foreign blob fails closed with ErrUnsealTamper.
func UnsealDEK(e *EphemeralKey, wrapped []byte) ([]byte, error) {
	var out unsafe.Pointer
	var n C.int
	if C.l23_unwrap(e.k, unsafe.Pointer(&wrapped[0]), C.int(len(wrapped)), &out, &n) != 0 {
		return nil, ErrUnsealTamper
	}
	defer C.free(out)
	return C.GoBytes(out, n), nil
}
