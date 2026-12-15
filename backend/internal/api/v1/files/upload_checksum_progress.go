package files

import (
	"crypto/sha256"
	"encoding"
	"encoding/hex"
	"hash"
)

func (session UploadSession) tracksChecksum() bool {
	return session.Checksum != ""
}

func (session UploadSession) restoreChecksumHasher() (hash.Hash, bool) {
	hasher := sha256.New()
	if session.ReceivedSize == 0 {
		return hasher, true
	}
	if session.ChecksumStateSize != session.ReceivedSize || len(session.ChecksumState) == 0 {
		return nil, false
	}
	if err := hasher.(encoding.BinaryUnmarshaler).UnmarshalBinary(session.ChecksumState); err != nil {
		return nil, false
	}
	return hasher, true
}

func (session *UploadSession) storeChecksumHasher(hasher hash.Hash) error {
	checksumState, err := hasher.(encoding.BinaryMarshaler).MarshalBinary()
	if err != nil {
		return err
	}
	session.ChecksumState = checksumState
	session.ChecksumStateSize = session.ReceivedSize
	return nil
}

func (session *UploadSession) forgetChecksumHasher() {
	session.ChecksumState = nil
	session.ChecksumStateSize = 0
}

func (session UploadSession) completedChecksum() (string, bool) {
	if session.ChecksumStateSize != session.Size {
		return "", false
	}
	hasher, isRestored := session.restoreChecksumHasher()
	if !isRestored {
		return "", false
	}
	return hex.EncodeToString(hasher.Sum(nil)), true
}
