package metadata

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/control"
	"github.com/Trytonottry/ofn/internal/identity"
)

func TestControlPlaneMetadataAnnouncementAndWithdrawal(t *testing.T) {
	domainID := newTestDomain(t)
	publicKey, privateKey, err := identity.GenerateSigningKey()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	store, err := OpenStore(filepath.Join(t.TempDir(), "metadata.cbor"))
	if err != nil {
		t.Fatal(err)
	}

	announcement, err := Sign(testObject(domainID, now), privateKey)
	if err != nil {
		t.Fatal(err)
	}
	epoch, err := control.NewSessionEpoch()
	if err != nil {
		t.Fatal(err)
	}
	announcementFrame, err := control.EncodeMessage(epoch, 1, control.MetadataAnnouncement{
		SignedMetadata: announcement,
	})
	if err != nil {
		t.Fatal(err)
	}
	receivedEpoch, sequence, payload, err := control.DecodeMessage(announcementFrame)
	if err != nil {
		t.Fatal(err)
	}
	if receivedEpoch != epoch || sequence != 1 {
		t.Fatalf("unexpected announcement envelope: epoch=%v sequence=%d", receivedEpoch, sequence)
	}
	if err := store.ApplyControlPayload(domainID, payload, publicKey, now, 0); err != nil {
		t.Fatalf("apply control-plane announcement: %v", err)
	}

	signature, err := SignWithdrawal(domainID, "domain-info", 1, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	withdrawalFrame, err := control.EncodeMessage(epoch, 2, control.MetadataWithdrawal{
		ObjectID:  "domain-info",
		Revision:  1,
		Signature: signature,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, withdrawalSequence, withdrawalPayload, err := control.DecodeMessage(withdrawalFrame)
	if err != nil {
		t.Fatal(err)
	}
	if withdrawalSequence != 2 {
		t.Fatalf("withdrawal sequence = %d, want 2", withdrawalSequence)
	}
	if err := store.ApplyControlPayload(domainID, withdrawalPayload, publicKey, now, 0); err != nil {
		t.Fatalf("apply control-plane withdrawal: %v", err)
	}

	replayFrame, err := control.EncodeMessage(epoch, 3, control.MetadataAnnouncement{
		SignedMetadata: announcement,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, replayPayload, err := control.DecodeMessage(replayFrame)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyControlPayload(domainID, replayPayload, publicKey, now, 0); !errors.Is(err, ErrObjectWithdrawn) {
		t.Fatalf("replayed announcement error = %v, want ErrObjectWithdrawn", err)
	}
}

func TestApplyControlPayloadRejectsUnrelatedMessage(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "metadata.cbor"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyControlPayload(newTestDomain(t), control.Heartbeat{}, nil, time.Now(), 0); !errors.Is(err, ErrUnsupportedControlPayload) {
		t.Fatalf("heartbeat payload error = %v, want ErrUnsupportedControlPayload", err)
	}
}
