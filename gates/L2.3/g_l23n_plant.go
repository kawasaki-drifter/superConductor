//go:build gate && darwin && cgo

// G-L23n's FIXTURE — the adversary's half, and only the adversary's half.
//
// WHY THIS IS A GATE-LOCAL FILE AND NOT A PRODUCT SEAM. G-L23m needed one (`PersistentKeyFromEphemeralForTest`)
// because it had to hand the SHIPPING type to a shipping function, and `*PersistentKey`'s field is a C type
// that no `_test.go` may name. G-L23n needs the opposite: it must put a key into the KEYCHAIN, which is
// outside the product entirely, and then call the shipping loader with nothing but a tag and a group — the
// two strings `cmd/scd/provision.go:36` passes. So nothing here is borrowed from `services/seal` and nothing
// here is added to it: the A03 exported-with-no-production-caller ledger stays at 14, and the product gains
// no test-only surface. cgo is not permitted in `_test.go`, hence a normal `.go` file in the gate package —
// the same shape `canary_needles.go` already has.
//
// EVERY C FUNCTION BELOW IS THE ADVERSARY, NOT THE PRODUCT. `l23n_plant_software_key` is a keychain write
// any code running as this user can do; `l23n_probe_find` REPLAYS `l23_persist_find`'s query verbatim so the
// gate can prove its own fixture landed where the product looks (docs/04 #3 — a fixture that never
// materialised makes every assertion downstream an assertion about nothing); `l23n_wrap_to_planted` is the
// ECIES wrap an attacker performs with the PUBLIC half, which needs no Enclave and no permission. The
// product's own `SealDEKPersistent` cannot be used for that step — it refuses a non-SE key, which is
// precisely the asymmetry OPEN-FINDINGS 24SEAL-P5 is about: the WRITE direction carries the refusal and the
// READ direction does not.
//
// C `static` is per-FILE, so these names do not collide with the identically-shaped helpers in
// `services/seal/seal_darwin.go`, and they are deliberately NOT shared with them: a fixture that reused the
// product's code would move with it, and this one has to stay still while the product is fixed.

package l23gate

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>

#define L23N_ALGO kSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA256AESGCM

// Plant a PERMANENT SOFTWARE P-256 key under (tag, group): isPermanent=true, no kSecAttrTokenID. This is
// the impostor `LoadOrCreatePersistentKey`'s find branch must not hand back. It carries no
// SecAccessControl on purpose — an access-control-free key is usable by its creating process without a
// keychain ACL prompt, and a prompt in an unmanned round is a hang, not a failure.
// Returns 0 on success; on failure returns -1 and writes the OSStatus/CFError code to *errOut.
static int l23n_plant_software_key(const char* tag, const char* group, long* errOut) {
    CFDataRef tagd = CFDataCreate(kCFAllocatorDefault, (const UInt8*)tag, (CFIndex)strlen(tag));
    CFStringRef grp = CFStringCreateWithCString(kCFAllocatorDefault, group, kCFStringEncodingUTF8);
    const void* pk[] = { kSecAttrIsPermanent, kSecAttrApplicationTag, kSecAttrAccessGroup };
    const void* pv[] = { kCFBooleanTrue, tagd, grp };
    CFDictionaryRef priv = CFDictionaryCreate(kCFAllocatorDefault, pk, pv, 3,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    int bits = 256;
    CFNumberRef sizeNum = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &bits);
    // NOTE: no kSecAttrTokenID -> software key. That single absent attribute is the whole finding.
    const void* keys[] = { kSecAttrKeyType, kSecAttrKeySizeInBits, kSecPrivateKeyAttrs };
    const void* vals[] = { kSecAttrKeyTypeECSECPrimeRandom, sizeNum, priv };
    CFDictionaryRef attrs = CFDictionaryCreate(kCFAllocatorDefault, keys, vals, 3,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    CFErrorRef e = NULL;
    SecKeyRef k = SecKeyCreateRandomKey(attrs, &e);
    if (k == NULL && errOut) *errOut = e ? (long)CFErrorGetCode(e) : -2;
    if (e) CFRelease(e);
    CFRelease(attrs); CFRelease(sizeNum); CFRelease(priv); CFRelease(tagd); CFRelease(grp);
    if (k == NULL) return -1;
    CFRelease(k);
    return 0;
}

// Replay of services/seal's l23_persist_find, attribute for attribute. The gate uses it to establish that
// its fixture is visible THROUGH THE PRODUCT'S OWN QUERY before asserting anything about the loader, and to
// establish afterwards that a refusal did not destroy the key. It is a copy rather than a call so that a
// fix which constrains the product's query (one of the three shapes 24SEAL-P5 leaves to the builder) does
// not also blind the gate's fixture check.
static SecKeyRef l23n_probe_find(const char* tag, const char* group) {
    CFDataRef tagd = CFDataCreate(kCFAllocatorDefault, (const UInt8*)tag, (CFIndex)strlen(tag));
    CFStringRef grp = CFStringCreateWithCString(kCFAllocatorDefault, group, kCFStringEncodingUTF8);
    const void* qk[] = { kSecClass, kSecAttrApplicationTag, kSecAttrKeyType, kSecAttrAccessGroup, kSecReturnRef };
    const void* qv[] = { kSecClassKey, tagd, kSecAttrKeyTypeECSECPrimeRandom, grp, kCFBooleanTrue };
    CFDictionaryRef q = CFDictionaryCreate(kCFAllocatorDefault, qk, qv, 5,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    SecKeyRef key = NULL;
    SecItemCopyMatching(q, (CFTypeRef*)&key);
    CFRelease(q); CFRelease(tagd); CFRelease(grp);
    return key;
}

// 1 = Secure-Enclave-resident, 0 = software, negative on error. Same discriminator the product uses.
static int l23n_is_se_resident(SecKeyRef k) {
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

// Wrap dek to the PUBLIC half of the key under (tag, group) — the attacker's step, which needs no Enclave
// and no private-key access. 0 on success. out is malloc'd.
static int l23n_wrap_to_planted(const char* tag, const char* group,
                                const void* dek, int dek_len, void** out, int* out_len) {
    SecKeyRef k = l23n_probe_find(tag, group);
    if (k == NULL) return -1;
    SecKeyRef pub = SecKeyCopyPublicKey(k);
    if (pub == NULL) { CFRelease(k); return -2; }
    CFDataRef plain = CFDataCreate(kCFAllocatorDefault, (const UInt8*)dek, dek_len);
    CFErrorRef err = NULL;
    CFDataRef ct = SecKeyCreateEncryptedData(pub, L23N_ALGO, plain, &err);
    CFRelease(plain); CFRelease(pub); CFRelease(k);
    if (ct == NULL) { if (err) CFRelease(err); return -3; }
    CFIndex n = CFDataGetLength(ct);
    void* buf = malloc(n); memcpy(buf, CFDataGetBytePtr(ct), n);
    *out = buf; *out_len = (int)n; CFRelease(ct);
    return 0;
}

static void l23n_release(SecKeyRef k){ if(k) CFRelease(k); }
static int l23n_isnull(SecKeyRef k){ return k==NULL ? 1 : 0; }
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// l23nPlantSoftwareKey plants the impostor. The returned error carries the OSStatus so a host that refuses
// the access group (-34018) is distinguishable from one that failed some other way — the gate reports the
// difference rather than skipping, because "this host cannot plant" and "this host was not asked" have been
// confused in this repo before (docs/06, never-fired vs working).
func l23nPlantSoftwareKey(tag, group string) error {
	ctag := C.CString(tag)
	defer C.free(unsafe.Pointer(ctag))
	cgrp := C.CString(group)
	defer C.free(unsafe.Pointer(cgrp))
	var code C.long
	if C.l23n_plant_software_key(ctag, cgrp, &code) != 0 {
		return fmt.Errorf("plant software key under tag=%q group=%q: OSStatus %d", tag, group, int(code))
	}
	return nil
}

// l23nFindResidency asks the PRODUCT'S query what is under (tag, group). found reports whether the query
// returned a key at all; resident is 1 for Secure-Enclave-resident, 0 for software, negative on error.
func l23nFindResidency(tag, group string) (found bool, resident int) {
	ctag := C.CString(tag)
	defer C.free(unsafe.Pointer(ctag))
	cgrp := C.CString(group)
	defer C.free(unsafe.Pointer(cgrp))
	k := C.l23n_probe_find(ctag, cgrp)
	if C.l23n_isnull(k) == 1 {
		return false, -1
	}
	defer C.l23n_release(k)
	return true, int(C.l23n_is_se_resident(k))
}

// l23nWrapToPlanted performs the adversary's ECIES wrap of dek to the planted key's public half.
func l23nWrapToPlanted(tag, group string, dek []byte) ([]byte, error) {
	ctag := C.CString(tag)
	defer C.free(unsafe.Pointer(ctag))
	cgrp := C.CString(group)
	defer C.free(unsafe.Pointer(cgrp))
	var out unsafe.Pointer
	var n C.int
	rc := C.l23n_wrap_to_planted(ctag, cgrp, unsafe.Pointer(&dek[0]), C.int(len(dek)), &out, &n)
	if rc != 0 {
		return nil, fmt.Errorf("wrap to planted key (rc %d)", int(rc))
	}
	defer C.free(out)
	return C.GoBytes(out, n), nil
}
