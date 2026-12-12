// Package nss creates temporary nss_wrapper passwd/group files so the
// container can present a remapped user identity on read-only root filesystems.
package nss

import (
	"fmt"
	"os"
)

// SetupNSSWrapper creates nss_wrapper temp files for the given uid/gid,
// sets LD_PRELOAD, NSS_WRAPPER_PASSWD, and NSS_WRAPPER_GROUP, and makes
// both files world-readable. This allows user identity override on
// read-only root filesystems where /etc/passwd cannot be modified.
func SetupNSSWrapper(uid, gid uint32) error {
	passwdFile, err := os.CreateTemp("", "nss_wrapper_passwd_*")
	if err != nil {
		return fmt.Errorf("create nss passwd temp: %w", err)
	}
	passwdPath := passwdFile.Name()

	groupFile, err := os.CreateTemp("", "nss_wrapper_group_*")
	if err != nil {
		_ = passwdFile.Close()
		_ = os.Remove(passwdPath)
		return fmt.Errorf("create nss group temp: %w", err)
	}
	groupPath := groupFile.Name()

	passwdLine := fmt.Sprintf("languagetool:x:%d:%d:languagetool gecos:/home/languagetool:/sbin/nologin\n", uid, gid)
	groupLine := fmt.Sprintf("languagetool:x:%d:\n", gid)

	if _, err := fmt.Fprint(passwdFile, passwdLine); err != nil {
		cleanup(passwdFile, groupFile)
		return fmt.Errorf("write nss passwd: %w", err)
	}
	if _, err := fmt.Fprint(groupFile, groupLine); err != nil {
		cleanup(passwdFile, groupFile)
		return fmt.Errorf("write nss group: %w", err)
	}

	if err := passwdFile.Close(); err != nil {
		cleanup(groupFile)
		return fmt.Errorf("close nss passwd: %w", err)
	}
	if err := groupFile.Close(); err != nil {
		return fmt.Errorf("close nss group: %w", err)
	}

	if err := os.Chmod(passwdPath, 0444); err != nil { //nolint:gosec // nss_wrapper files must be world-readable
		return fmt.Errorf("chmod nss passwd: %w", err)
	}
	if err := os.Chmod(groupPath, 0444); err != nil { //nolint:gosec // nss_wrapper files must be world-readable
		return fmt.Errorf("chmod nss group: %w", err)
	}

	for k, v := range map[string]string{
		"LD_PRELOAD":         "/usr/lib/libnss_wrapper.so",
		"NSS_WRAPPER_PASSWD": passwdPath,
		"NSS_WRAPPER_GROUP":  groupPath,
	} {
		if err := os.Setenv(k, v); err != nil {
			return fmt.Errorf("setenv %s: %w", k, err)
		}
	}
	return nil
}

// cleanup closes and removes the given temp files. It is best-effort and only
// used on error paths where the original error is the one worth returning.
func cleanup(files ...*os.File) {
	for _, f := range files {
		_ = f.Close()
		_ = os.Remove(f.Name())
	}
}
