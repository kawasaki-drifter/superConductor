// Command se-persist-gate is the Phase-10 WS4 PERSISTENT Secure-Enclave key gate — the on-hardware proof
// that a PERMANENT (isPermanent=true, keychain-persisted) SE key, created from a signed .app bundle with
// an embedded provisioning profile carrying the Team-ID keychain-access-group, (a) creates WITHOUT
// errSecMissingEntitlement, (b) is NON-EXTRACTABLE, and (c) PERSISTS ACROSS PROCESSES — the property the
// WS2 ephemeral test structurally cannot show.
//
// It is driven CROSS-PROCESS by scripts/se-persistent-hardware-test.sh: the same bundle binary is invoked
// as three separate processes —
//
//	create   : create the permanent SE key in the access group; sign a challenge; print the pubkey + sig.
//	use      : in a FRESH process, FIND the same key by tag+group (SecItemCopyMatching), sign the same
//	           challenge, and print the sig — a byte-identical ECDSA is not expected (nonce), so the gate
//	           verifies BOTH sigs against the create-process pubkey to prove it's the SAME persisted key.
//	checkgone: after a delete, confirm SecItemCopyMatching no longer finds the key.
//	delete   : delete the key (SecItemDelete) — crypto-shred of this device identity.
//
// This binary REQUIRES the entitlement to be honored (a provisioning-profile-backed signature). Run
// unsigned / ad-hoc it is AMFI-killed or errSecMissingEntitlement — by design; it is a hardware gate.
//
// The keychain access group is TEAMID.KEYGROUP, provided via env (SC_SE_ACCESS_GROUP) so the Team ID is
// never hardcoded.
package main

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>
#include <string.h>

static CFStringRef s(const char* c){ return CFStringCreateWithCString(kCFAllocatorDefault, c, kCFStringEncodingUTF8); }
static CFDataRef tagd(void){ return CFDataCreate(kCFAllocatorDefault, (const UInt8*)"com.superconductor.persist-gate", 31); }

// create: permanent SE key in the access group; return 0 + pubkey(out)+sig(out) over a fixed digest, else <0.
static int sc_create(const char* group, void** pub, int* publen, void** sig, int* siglen) {
    CFStringRef grp = s(group); CFDataRef tag = tagd();
    SecAccessControlRef ac = SecAccessControlCreateWithFlags(kCFAllocatorDefault,
        kSecAttrAccessibleWhenUnlockedThisDeviceOnly, kSecAccessControlPrivateKeyUsage, NULL);
    if (!ac) return -1;
    const void* pk[] = { kSecAttrIsPermanent, kSecAttrApplicationTag, kSecAttrAccessControl, kSecAttrAccessGroup };
    const void* pv[] = { kCFBooleanTrue, tag, ac, grp };
    CFDictionaryRef priv = CFDictionaryCreate(kCFAllocatorDefault, pk, pv, 4, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    int bits = 256; CFNumberRef sz = CFNumberCreate(kCFAllocatorDefault, kCFNumberIntType, &bits);
    const void* k[] = { kSecAttrKeyType, kSecAttrKeySizeInBits, kSecAttrTokenID, kSecPrivateKeyAttrs };
    const void* v[] = { kSecAttrKeyTypeECSECPrimeRandom, sz, kSecAttrTokenIDSecureEnclave, priv };
    CFDictionaryRef attrs = CFDictionaryCreate(kCFAllocatorDefault, k, v, 4, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    CFErrorRef e = NULL;
    SecKeyRef key = SecKeyCreateRandomKey(attrs, &e);
    if (!key) { long c = e?CFErrorGetCode(e):0; return (int)(c ? c : -2); }
    // non-extractability: private export must fail
    CFDataRef exp = SecKeyCopyExternalRepresentation(key, NULL);
    if (exp) { CFRelease(exp); CFRelease(key); return -3; }
    // pubkey out
    SecKeyRef pubk = SecKeyCopyPublicKey(key);
    CFDataRef pd = SecKeyCopyExternalRepresentation(pubk, NULL); CFRelease(pubk);
    *publen = (int)CFDataGetLength(pd); *pub = malloc(*publen); memcpy(*pub, CFDataGetBytePtr(pd), *publen); CFRelease(pd);
    // sign fixed digest
    unsigned char dig[32]; memset(dig, 0x5A, 32); CFDataRef dd = CFDataCreate(kCFAllocatorDefault, dig, 32);
    CFDataRef sg = SecKeyCreateSignature(key, kSecKeyAlgorithmECDSASignatureDigestX962SHA256, dd, NULL);
    if (!sg) { CFRelease(key); return -4; }
    *siglen = (int)CFDataGetLength(sg); *sig = malloc(*siglen); memcpy(*sig, CFDataGetBytePtr(sg), *siglen); CFRelease(sg);
    CFRelease(dd); CFRelease(key);
    return 0;
}

// find the key by tag+group (fresh process). Returns SecKeyRef or NULL.
static SecKeyRef sc_find(const char* group) {
    CFStringRef grp = s(group); CFDataRef tag = tagd();
    const void* k[] = { kSecClass, kSecAttrApplicationTag, kSecAttrKeyType, kSecAttrAccessGroup, kSecReturnRef };
    const void* v[] = { kSecClassKey, tag, kSecAttrKeyTypeECSECPrimeRandom, grp, kCFBooleanTrue };
    CFDictionaryRef q = CFDictionaryCreate(kCFAllocatorDefault, k, v, 5, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    SecKeyRef key = NULL; SecItemCopyMatching(q, (CFTypeRef*)&key); return key;
}

// use: in a fresh process, find the persisted key and sign the fixed digest. 0 + sig, else <0.
static int sc_use(const char* group, void** sig, int* siglen) {
    SecKeyRef key = sc_find(group);
    if (!key) return -10;
    unsigned char dig[32]; memset(dig, 0x5A, 32); CFDataRef dd = CFDataCreate(kCFAllocatorDefault, dig, 32);
    CFDataRef sg = SecKeyCreateSignature(key, kSecKeyAlgorithmECDSASignatureDigestX962SHA256, dd, NULL);
    CFRelease(key); CFRelease(dd);
    if (!sg) return -11;
    *siglen = (int)CFDataGetLength(sg); *sig = malloc(*siglen); memcpy(*sig, CFDataGetBytePtr(sg), *siglen); CFRelease(sg);
    return 0;
}

static int sc_delete(const char* group) {
    CFStringRef grp = s(group); CFDataRef tag = tagd();
    const void* k[] = { kSecClass, kSecAttrApplicationTag, kSecAttrKeyType, kSecAttrAccessGroup };
    const void* v[] = { kSecClassKey, tag, kSecAttrKeyTypeECSECPrimeRandom, grp };
    CFDictionaryRef q = CFDictionaryCreate(kCFAllocatorDefault, k, v, 4, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    OSStatus st = SecItemDelete(q);
    return (st == errSecSuccess || st == errSecItemNotFound) ? 0 : (int)st;
}

// checkgone: 0 if the key is NOT found (deleted), 1 if it still exists (failure).
static int sc_checkgone(const char* group) {
    SecKeyRef key = sc_find(group);
    if (key) { CFRelease(key); return 1; }
    return 0;
}
*/
import "C"

import (
	"superconductor/services/seal"
	"encoding/base64"
	"fmt"
	"os"
	"unsafe"
)

func group() string {
	g := os.Getenv("SC_SE_ACCESS_GROUP")
	if g == "" {
		fmt.Fprintln(os.Stderr, "SC_SE_ACCESS_GROUP required (TEAMID.keygroup)")
		os.Exit(2)
	}
	return g
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: se-persist-gate create|use|checkgone|delete")
		os.Exit(2)
	}
	cg := C.CString(group())
	defer C.free(unsafe.Pointer(cg))

	switch os.Args[1] {
	case "create":
		var pub, sig unsafe.Pointer
		var publen, siglen C.int
		if rc := C.sc_create(cg, &pub, &publen, &sig, &siglen); rc != 0 {
			fmt.Fprintf(os.Stderr, "create failed rc=%d (rc=-34018 keychain-denied / <0 SE error / AMFI-killed if no profile)\n", int(rc))
			os.Exit(1)
		}
		// print pubkey + sig (base64) for the driver to verify persistence across processes
		fmt.Printf("PUB %s\n", base64.StdEncoding.EncodeToString(C.GoBytes(pub, publen)))
		fmt.Printf("SIG %s\n", base64.StdEncoding.EncodeToString(C.GoBytes(sig, siglen)))
		fmt.Println("OK create: permanent SE key created + non-extractable + signed")
	case "use":
		var sig unsafe.Pointer
		var siglen C.int
		if rc := C.sc_use(cg, &sig, &siglen); rc != 0 {
			fmt.Fprintf(os.Stderr, "use failed rc=%d (-10 = key NOT found in a fresh process → did not persist)\n", int(rc))
			os.Exit(1)
		}
		fmt.Printf("SIG %s\n", base64.StdEncoding.EncodeToString(C.GoBytes(sig, siglen)))
		fmt.Println("OK use: found the PERSISTED key in a fresh process + signed")
	case "checkgone":
		if rc := C.sc_checkgone(cg); rc != 0 {
			fmt.Fprintln(os.Stderr, "checkgone FAILED: key still present after delete")
			os.Exit(1)
		}
		fmt.Println("OK checkgone: key is gone after delete (crypto-shred)")
	case "delete":
		if rc := C.sc_delete(cg); rc != 0 {
			fmt.Fprintf(os.Stderr, "delete failed rc=%d\n", int(rc))
			os.Exit(1)
		}
		fmt.Println("OK delete")
	case "wrapdek":
		// Prove the NEW services/seal persistent API: create-or-load the persistent SE key, wrap a fixed
		// DEK, print the wrapped blob. A fresh process (unwrapdek) must recover the SAME DEK.
		pk, err := seal.LoadOrCreatePersistentKey("com.superconductor.seal-dek", group())
		if err != nil {
			fmt.Fprintf(os.Stderr, "wrapdek: LoadOrCreatePersistentKey: %v\n", err)
			os.Exit(1)
		}
		defer pk.Close()
		dek := []byte("DEK-0123456789abcdef0123456789abX") // 33 bytes fixed test DEK
		wrapped, err := seal.SealDEKPersistent(pk, dek)
		if err != nil {
			fmt.Fprintf(os.Stderr, "wrapdek: SealDEKPersistent: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("WRAPPED %s\n", base64.StdEncoding.EncodeToString(wrapped))
		fmt.Println("OK wrapdek: persistent SE key wrapped the DEK")
	case "unwrapdek":
		// Fresh process: FIND the persisted key, unwrap the blob from stdin (arg), assert DEK matches.
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: unwrapdek <base64-wrapped>")
			os.Exit(2)
		}
		wrapped, derr := base64.StdEncoding.DecodeString(os.Args[2])
		if derr != nil {
			fmt.Fprintf(os.Stderr, "unwrapdek: bad base64: %v\n", derr)
			os.Exit(2)
		}
		pk, err := seal.LoadOrCreatePersistentKey("com.superconductor.seal-dek", group())
		if err != nil {
			fmt.Fprintf(os.Stderr, "unwrapdek: load persisted key (did it persist?): %v\n", err)
			os.Exit(1)
		}
		defer pk.Close()
		got, err := seal.UnsealDEKPersistent(pk, wrapped)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unwrapdek: UnsealDEKPersistent: %v\n", err)
			os.Exit(1)
		}
		if string(got) != "DEK-0123456789abcdef0123456789abX" {
			fmt.Fprintf(os.Stderr, "unwrapdek: DEK MISMATCH — got %q\n", string(got))
			os.Exit(1)
		}
		fmt.Println("OK unwrapdek: fresh process recovered the SAME DEK via the persisted SE key")
	case "deldek":
		if err := seal.DeletePersistentKey("com.superconductor.seal-dek", group()); err != nil {
			fmt.Fprintf(os.Stderr, "deldek: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("OK deldek: persistent DEK-wrap key crypto-shredded")
	default:
		fmt.Fprintln(os.Stderr, "unknown subcommand")
		os.Exit(2)
	}
}
