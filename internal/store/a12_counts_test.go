package store

import "testing"

// Nachbesserung 1 zu A12 (CodeQL): Ein Zähler mit einer UID außerhalb
// 1…MaxUint32 ist kein gültiger Eintrag.
func TestA12N1ParseCleanupKeyBounds(t *testing.T) {
	for key, ok := range map[string]bool{
		cleanupKeyPrefix + "3/7/9":          true,
		cleanupKeyPrefix + "3/7/4294967295": true,
		cleanupKeyPrefix + "3/7/4294967296": false,
		cleanupKeyPrefix + "3/7/0":          false,
		cleanupKeyPrefix + "3/7/-1":         false,
		cleanupKeyPrefix + "0/7/9":          false,
	} {
		if _, got := parseCleanupKey(key); got != ok {
			t.Errorf("%s: %v, want %v", key, got, ok)
		}
	}
	if ValidUID(0) || !ValidUID(1) || ValidUID(1<<32) {
		t.Fatal("ValidUID")
	}
}
