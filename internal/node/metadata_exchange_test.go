package node

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/Trytonottry/ofn/internal/identity"
	"github.com/Trytonottry/ofn/internal/metadata"
	"github.com/Trytonottry/ofn/internal/transport"
)

func TestTwoNodesExchangeSignedMetadataAndWithdrawal(t *testing.T) {
	directory := t.TempDir()
	domainA, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	domainB, err := identity.NewDomainID()
	if err != nil {
		t.Fatal(err)
	}
	certA, certDERA := writeTestCertificate(t, "metadata-domain-a")
	certB, certDERB := writeTestCertificate(t, "metadata-domain-b")
	publicA, privateA, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicB, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	nodeA := newTestNode(t, directory, "metadata-a", domainA, domainB, certA, certDERA, certDERB, publicB)
	nodeB := newTestNode(t, directory, "metadata-b", domainB, domainA, certB, certDERB, certDERA, publicA)
	outbox := filepath.Join(directory, "outbox")
	nodeA.config.OutboxDirectory = outbox

	now := time.Now().UTC()
	announcement, err := metadata.CreateAnnouncementRecord(metadata.Object{
		DomainID: domainA, ObjectID: "domain-card", ObjectType: "domain",
		Revision: 1, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(),
		Payload: []byte("domain A metadata"),
	}, privateA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metadata.WriteOutboxRecord(outbox, "domain-card", 1, announcement); err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverResult := make(chan error, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			serverResult <- acceptErr
			return
		}
		serverResult <- nodeB.handleConnection(ctx, conn, transport.PeerRoleServer)
	}()

	clientConn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	clientResult := make(chan error, 1)
	go func() {
		clientResult <- nodeA.handleConnection(ctx, clientConn, transport.PeerRoleClient)
	}()

	waitForMetadata(t, nodeB, domainA, "domain-card", false, 1)

	// Queue a new announcement and withdrawal while the control session is already active.
	withdrawnAnnouncement, err := metadata.CreateAnnouncementRecord(metadata.Object{
		DomainID: domainA, ObjectID: "withdrawn-card", ObjectType: "domain",
		Revision: 3, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Hour).Unix(),
		Payload: []byte("metadata to be withdrawn"),
	}, privateA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metadata.WriteOutboxRecord(outbox, "withdrawn-card", 3, withdrawnAnnouncement); err != nil {
		t.Fatal(err)
	}
	withdrawal, err := metadata.CreateWithdrawalRecord(domainA, "withdrawn-card", 3, privateA)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metadata.WriteOutboxRecord(outbox, "withdrawn-card", 3, withdrawal); err != nil {
		t.Fatal(err)
	}
	waitForMetadata(t, nodeB, domainA, "withdrawn-card", true, 3)

	cancel()
	_ = listener.Close()
	for name, result := range map[string]<-chan error{"client": clientResult, "server": serverResult} {
		select {
		case err := <-result:
			if err != nil {
				t.Fatalf("%s session returned error: %v", name, err)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("%s session did not stop after cancellation", name)
		}
	}
}

func waitForMetadata(t *testing.T, instance *Node, domain identity.DomainID, objectID string, withdrawn bool, revision uint64) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		entry, ok := instance.store.Get(domain, objectID)
		if ok && entry.Withdrawn == withdrawn && entry.Revision == revision {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	entry, ok := instance.store.Get(domain, objectID)
	t.Fatalf("metadata %q not received as expected: entry=%+v exists=%v", objectID, entry, ok)
}
