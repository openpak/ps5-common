package accountcore

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// h2cCore wraps Memory in an unencrypted HTTP/2 gRPC server speaking the exact wire
// format of openpak.account.v1.{Links,Social,Sessions} so Client tests verify framing
// and field numbers end-to-end.
type h2cCore struct {
	mem *Memory
	key string
}

func (h *h2cCore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	writeStatus := func(code int, msg string) {
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set(http.TrailerPrefix+"Grpc-Status", strconv.Itoa(code))
		w.Header().Set(http.TrailerPrefix+"Grpc-Message", msg)
	}
	if r.Header.Get("X-Internal-Key") != h.key || r.Header.Get("Content-Type") != "application/grpc" {
		writeStatus(CodeUnauthenticated, "missing internal credentials")
		return
	}
	body, _ := io.ReadAll(r.Body)
	if len(body) < 5 || int(binary.BigEndian.Uint32(body[1:5])) != len(body)-5 {
		writeStatus(CodeInvalidArgument, "bad frame")
		return
	}
	payload := body[5:]
	in := parseFields(payload)
	ctx := r.Context()

	var out pb
	var err error
	switch r.URL.Path {
	case linksService + "GetLinkBySubject":
		var l *Link
		l, err = h.mem.GetLinkBySubject(ctx, in.str(1), in.str(2))
		if err == nil {
			out.str(1, l.LinkID)
			out.str(2, l.AccountID)
			out.varint(3, uint64(l.State))
			out.str(4, l.SubjectID)
			out.str(5, l.PublicCode)
		}
	case linksService + "GetActiveLinkByAccount":
		var l *Link
		l, err = h.mem.GetActiveLinkByAccount(ctx, in.str(1), in.str(2))
		if err == nil {
			out.str(1, l.LinkID)
			out.str(2, l.AccountID)
			out.varint(3, uint64(l.State))
			out.str(4, l.SubjectID)
			out.str(5, l.PublicCode)
		}
	case socialService + "RequestFriend":
		var st FriendState
		st, err = h.mem.RequestFriend(ctx, in.str(1), in.str(2), in.str(3))
		if err == nil {
			out.str(1, "f1")
			out.varint(2, uint64(st))
		}
	case socialService + "AcceptFriend":
		var st FriendState
		st, err = h.mem.AcceptFriend(ctx, in.str(1), in.str(2), in.str(3))
		if err == nil {
			out.varint(1, uint64(st))
		}
	case socialService + "RemoveFriend":
		err = h.mem.RemoveFriend(ctx, in.str(1), in.str(2))
	case socialService + "ListFriends":
		var fs []Friend
		fs, err = h.mem.ListFriends(ctx, in.str(1))
		if err == nil {
			for _, f := range fs {
				var m pb
				m.str(1, f.AccountID)
				m.str(2, f.DisplayName)
				m.varint(3, uint64(f.LastSeenUnix))
				m.varint(4, uint64(f.FriendsSinceUnix))
				out.msg(1, m)
			}
		}
	case socialService + "ListIncomingRequests":
		var fs []Friend
		fs, err = h.mem.ListIncomingRequests(ctx, in.str(1))
		if err == nil {
			for _, f := range fs {
				var m pb
				m.str(1, f.AccountID)
				m.str(2, f.DisplayName)
				out.msg(1, m)
			}
		}
	case socialService + "ListOutgoingRequests":
		var fs []Friend
		fs, err = h.mem.ListOutgoingRequests(ctx, in.str(1))
		if err == nil {
			for _, f := range fs {
				var m pb
				m.str(1, f.AccountID)
				m.str(2, f.DisplayName)
				out.msg(1, m)
			}
		}
	case socialService + "GetRelationship":
		var rel Relationship
		rel, err = h.mem.GetRelationship(ctx, in.str(1), in.str(2))
		if err == nil {
			out.varint(1, uint64(rel))
		}
	case socialService + "CheckInteraction":
		var allowed bool
		var reason DenialReason
		allowed, reason, err = h.mem.CheckInteraction(ctx, in.str(1), in.str(2), InteractionKind(in.num(3)))
		if err == nil {
			if allowed {
				out.varint(1, 1)
			}
			out.varint(2, uint64(reason))
		}
	case socialService + "Block":
		err = h.mem.Block(ctx, in.str(1), in.str(2))
	case socialService + "Unblock":
		err = h.mem.Unblock(ctx, in.str(1), in.str(2))
	case socialService + "ListBlocks":
		var bs []BlockedAccount
		bs, err = h.mem.ListBlocks(ctx, in.str(1))
		if err == nil {
			for _, b := range bs {
				var m pb
				m.str(1, b.AccountID)
				m.str(2, b.DisplayName)
				m.varint(3, uint64(b.BlockedAtUnix))
				out.msg(1, m)
			}
		}
	case sessionsService + "RegisterSession":
		var sid string
		var lease int32
		sid, lease, err = h.mem.RegisterSession(ctx, RegisterSessionRequest{
			AccountID:    in.str(1),
			Namespace:    in.str(2),
			TitleID:      in.str(3),
			EndpointRef:  in.str(4),
			LeaseSeconds: int32(in.num(5)),
			Client:       in.str(6),
			OS:           in.str(7),
		})
		if err == nil {
			out.str(1, sid)
			out.varint(2, uint64(lease))
		}
	case sessionsService + "Heartbeat":
		var lease int32
		lease, err = h.mem.Heartbeat(ctx, in.str(1))
		if err == nil {
			out.varint(1, uint64(lease))
		}
	case sessionsService + "ExpireSession":
		err = h.mem.ExpireSession(ctx, in.str(1))
	case sessionsService + "GetPresence":
		rawIDs := parseRepeatedBytes(payload, 1)
		ids := make([]string, 0, len(rawIDs))
		for _, b := range rawIDs {
			ids = append(ids, string(b))
		}
		var ps []Presence
		ps, err = h.mem.GetPresence(ctx, ids)
		if err == nil {
			for _, p := range ps {
				var m pb
				m.str(1, p.AccountID)
				m.str(2, p.Namespace)
				m.str(3, p.TitleID)
				m.varint(4, uint64(p.SinceUnix))
				m.str(5, p.NodeID)
				m.str(6, p.Client)
				m.str(7, p.OS)
				out.msg(1, m)
			}
		}
	default:
		writeStatus(12, "unimplemented")
		return
	}

	if err != nil {
		var ae *Error
		if errors.As(err, &ae) {
			writeStatus(ae.Code, ae.Message)
			return
		}
		writeStatus(13, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/grpc")
	fr := make([]byte, 5, 5+len(out))
	binary.BigEndian.PutUint32(fr[1:], uint32(len(out)))
	_, _ = w.Write(append(fr, out...))
	writeStatus(0, "")
}

func newH2CClient(t *testing.T) (*Memory, *Client) {
	t.Helper()
	mem := NewMemory()
	srv := httptest.NewUnstartedServer(&h2cCore{mem: mem, key: testKey})
	srv.Config.Protocols = new(http.Protocols)
	srv.Config.Protocols.SetUnencryptedHTTP2(true)
	srv.Start()
	t.Cleanup(srv.Close)
	cl, err := New(srv.URL, testKey, nil)
	if err != nil {
		t.Fatal(err)
	}
	return mem, cl
}

func TestSocialWireRoundTrip(t *testing.T) {
	_, cl := newH2CClient(t)
	ctx := context.Background()
	a := "11111111-1111-1111-1111-111111111111"
	b := "22222222-2222-2222-2222-222222222222"

	st, err := cl.RequestFriend(ctx, a, b, "")
	if err != nil || st != FriendStatePending {
		t.Fatalf("RequestFriend: %v %v", st, err)
	}
	// Reverse request fails with FailedPrecondition (mirrors core ErrReversePending).
	if _, err := cl.RequestFriend(ctx, b, a, ""); !IsFailedPrecondition(err) {
		t.Fatalf("want FailedPrecondition for reverse pending, got %v", err)
	}
	out, err := cl.ListOutgoingRequests(ctx, a)
	if err != nil || len(out) != 1 || out[0].AccountID != b {
		t.Fatalf("ListOutgoing: %+v %v", out, err)
	}
	inc, err := cl.ListIncomingRequests(ctx, b)
	if err != nil || len(inc) != 1 || inc[0].AccountID != a {
		t.Fatalf("ListIncoming: %+v %v", inc, err)
	}
	if rel, err := cl.GetRelationship(ctx, a, b); err != nil || rel != RelPendingOutgoing {
		t.Fatalf("rel a->b: %v %v", rel, err)
	}
	if rel, err := cl.GetRelationship(ctx, b, a); err != nil || rel != RelPendingIncoming {
		t.Fatalf("rel b->a: %v %v", rel, err)
	}
	if ok, reason, err := cl.CheckInteraction(ctx, a, b, InteractionDiscover); err != nil || ok || reason != DenialNotFriends {
		t.Fatalf("CheckInteraction before accept: %v %v %v", ok, reason, err)
	}
	if st, err := cl.AcceptFriend(ctx, b, a, ""); err != nil || st != FriendStateAccepted {
		t.Fatalf("AcceptFriend: %v %v", st, err)
	}
	fs, err := cl.ListFriends(ctx, a)
	if err != nil || len(fs) != 1 || fs[0].AccountID != b {
		t.Fatalf("ListFriends: %+v %v", fs, err)
	}
	if ok, reason, err := cl.CheckInteraction(ctx, a, b, InteractionMessage); err != nil || !ok || reason != DenialAllowed {
		t.Fatalf("CheckInteraction after accept: %v %v %v", ok, reason, err)
	}

	// Block & Unblock
	if err := cl.Block(ctx, a, b); err != nil {
		t.Fatalf("Block: %v", err)
	}
	if ok, reason, err := cl.CheckInteraction(ctx, a, b, InteractionDiscover); err != nil || ok || reason != DenialBlocked {
		t.Fatalf("CheckInteraction while blocked: %v %v %v", ok, reason, err)
	}
	if rel, err := cl.GetRelationship(ctx, a, b); err != nil || rel != RelBlockedBySelf {
		t.Fatalf("rel blocked self: %v %v", rel, err)
	}
	if rel, err := cl.GetRelationship(ctx, b, a); err != nil || rel != RelBlockedByOther {
		t.Fatalf("rel blocked other: %v %v", rel, err)
	}
	bl, err := cl.ListBlocks(ctx, a)
	if err != nil || len(bl) != 1 || bl[0].AccountID != b {
		t.Fatalf("ListBlocks: %+v %v", bl, err)
	}
	if err := cl.Unblock(ctx, a, b); err != nil {
		t.Fatalf("Unblock: %v", err)
	}
	if err := cl.RemoveFriend(ctx, a, b); err != nil {
		t.Fatalf("RemoveFriend: %v", err)
	}
	if rel, err := cl.GetRelationship(ctx, a, b); err != nil || rel != RelNone {
		t.Fatalf("rel after remove: %v %v", rel, err)
	}
}

func TestSessionsWireRoundTrip(t *testing.T) {
	mem, cl := newH2CClient(t)
	now := time.Unix(1_800_000_000, 0)
	mem.SetNow(func() time.Time { return now })
	ctx := context.Background()
	a := "11111111-1111-1111-1111-111111111111"

	sid, lease, err := cl.RegisterSession(ctx, RegisterSessionRequest{
		AccountID: a, Namespace: Namespace, TitleID: "PPSA00001_00",
		EndpointRef: "ps5-friends", LeaseSeconds: 300, Client: "ps5",
	})
	if err != nil || sid == "" || lease != 300 {
		t.Fatalf("RegisterSession: %q %d %v", sid, lease, err)
	}
	ps, err := cl.GetPresence(ctx, []string{a})
	if err != nil || len(ps) != 1 || ps[0].TitleID != "PPSA00001_00" || ps[0].Namespace != Namespace {
		t.Fatalf("GetPresence: %+v %v", ps, err)
	}
	if lease, err := cl.Heartbeat(ctx, sid); err != nil || lease != 300 {
		t.Fatalf("Heartbeat: %d %v", lease, err)
	}
	if err := cl.ExpireSession(ctx, sid); err != nil {
		t.Fatalf("ExpireSession: %v", err)
	}
	ps, err = cl.GetPresence(ctx, []string{a})
	if err != nil || len(ps) != 0 {
		t.Fatalf("GetPresence after expire: %+v %v", ps, err)
	}
}

func TestResolveAndProject(t *testing.T) {
	mem, cl := newH2CClient(t)
	ctx := context.Background()
	uuidA := "11111111-1111-1111-1111-111111111111"
	uuidB := "22222222-2222-2222-2222-222222222222"

	l, _ := mem.ReserveLink(ctx, uuidA, Namespace, "1001", "")
	_, _ = mem.ActivateLink(ctx, l.LinkID, "")
	_ = mem.SetLinkPublicCode(ctx, l.LinkID, "AlicePS5", "")

	// UUID passes through lowercased without needing a link.
	got, err := ResolveCoreAccount(ctx, cl, "11111111-1111-1111-1111-111111111111")
	if err != nil || got != uuidA {
		t.Fatalf("UUID resolve: %q %v", got, err)
	}
	// PSN subject resolves to core UUID.
	got, err = ResolveCoreAccount(ctx, cl, "1001")
	if err != nil || got != uuidA {
		t.Fatalf("subject resolve: %q %v", got, err)
	}
	// Unknown subject -> NotFound.
	if _, err := ResolveCoreAccount(ctx, cl, "9999"); !IsNotFound(err) {
		t.Fatalf("want NotFound, got %v", err)
	}
	// Active link projects PSN subject + online id.
	psnID, oid, err := ProjectPSNAccount(ctx, cl, uuidA)
	if err != nil || psnID != "1001" || oid != "AlicePS5" {
		t.Fatalf("ProjectPSNAccount linked: %q %q %v", psnID, oid, err)
	}
	// Account without PS5 link falls back to core UUID.
	psnID, oid, err = ProjectPSNAccount(ctx, cl, uuidB)
	if err != nil || psnID != uuidB || oid != "" {
		t.Fatalf("ProjectPSNAccount unlinked: %q %q %v", psnID, oid, err)
	}
}

func TestNotConfiguredSocialAndSessions(t *testing.T) {
	ctx := context.Background()
	var sc SocialCore = NotConfigured{}
	var ss SessionsCore = NotConfigured{}
	if _, err := sc.ListFriends(ctx, "a"); !errors.Is(err, ErrNotConfigured) {
		t.Fatal(err)
	}
	if _, err := ss.GetPresence(ctx, []string{"a"}); !errors.Is(err, ErrNotConfigured) {
		t.Fatal(err)
	}
}
