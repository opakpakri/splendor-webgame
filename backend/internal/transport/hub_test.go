package transport

import "testing"

func TestReconnectBeforeOldClientClosesKeepsPlayerConnected(t *testing.T) {
	h := NewHub()
	code := h.CreateRoom(15, 4, false, 0, "")
	rs, ok := h.GetRoomSession(code)
	if !ok {
		t.Fatalf("expected room %s to exist", code)
	}

	c1 := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, c1, "Opak", "tok-1", ""); err != nil {
		t.Fatalf("first join failed: %v", err)
	}

	// Simulasi refresh/reconnect sebelum koneksi lama selesai ditutup di server
	c2 := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, c2, "Opak", "tok-1", ""); err != nil {
		t.Fatalf("reconnect join failed: %v", err)
	}

	// Koneksi lama baru memanggil RemoveClient setelah koneksi baru sudah masuk
	h.RemoveClient(c1)

	rs.Room.Mu.RLock()
	connected := rs.Room.Players[0].Connected
	rs.Room.Mu.RUnlock()

	if !connected {
		t.Fatalf("expected player to remain Connected=true when new client is active, got false")
	}

	rs.Mu.RLock()
	_, c2Active := rs.Clients[c2]
	rs.Mu.RUnlock()
	if !c2Active {
		t.Fatalf("expected new client c2 to remain in rs.Clients")
	}

	// Koneksi baru benar-benar putus -> harus menjadi false
	h.RemoveClient(c2)

	rs.Room.Mu.RLock()
	connectedAfterLastClose := rs.Room.Players[0].Connected
	rs.Room.Mu.RUnlock()
	if connectedAfterLastClose {
		t.Fatalf("expected player Connected=false after last active client removed")
	}

	// Reconnect lagi -> kembali true
	c3 := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, c3, "Opak", "tok-1", ""); err != nil {
		t.Fatalf("rejoin after disconnect failed: %v", err)
	}

	rs.Room.Mu.RLock()
	reconnected := rs.Room.Players[0].Connected
	rs.Room.Mu.RUnlock()
	if !reconnected {
		t.Fatalf("expected player Connected=true after reconnecting")
	}
}

func TestRoomPasswordAndListRooms(t *testing.T) {
	h := NewHub()
	code := h.CreateRoom(20, 4, false, 60, "123456")
	rs, ok := h.GetRoomSession(code)
	if !ok {
		t.Fatalf("expected room %s to exist", code)
	}

	cHost := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, cHost, "Host", "tok-host", "123456"); err != nil {
		t.Fatalf("host join with valid password failed: %v", err)
	}

	rooms := h.ListRooms()
	if len(rooms) != 1 || rooms[0].RoomCode != code || !rooms[0].HasPassword || rooms[0].HostName != "Host" {
		t.Fatalf("unexpected ListRooms output: %+v", rooms)
	}

	cGuest := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, cGuest, "Guest", "tok-guest", ""); err == nil {
		t.Fatalf("expected error when joining password-protected room with empty password")
	}
	if err := h.JoinOrReconnect(rs, cGuest, "Guest", "tok-guest", "abc"); err == nil {
		t.Fatalf("expected error when joining password-protected room with non-numeric password")
	}
	if err := h.JoinOrReconnect(rs, cGuest, "Guest", "tok-guest", "654321"); err == nil {
		t.Fatalf("expected error when joining password-protected room with wrong password")
	}
	if err := h.JoinOrReconnect(rs, cGuest, "Guest", "tok-guest", "123456"); err != nil {
		t.Fatalf("expected guest join with valid password to succeed, got: %v", err)
	}

	// Reconnect tidak perlu password lagi
	cGuest2 := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, cGuest2, "Guest", "tok-guest", ""); err != nil {
		t.Fatalf("expected reconnect without password to succeed, got: %v", err)
	}

	// Disconnect biasa (RemoveClient) mempertahankan pemain dengan Connected=false
	h.RemoveClient(cGuest2)
	rs.Room.Mu.RLock()
	if len(rs.Room.Players) != 2 || rs.Room.Players[1].Connected {
		rs.Room.Mu.RUnlock()
		t.Fatalf("expected Guest to stay in room with Connected=false on disconnect")
	}
	rs.Room.Mu.RUnlock()

	// LeaveRoom (tombol Keluar) menghapus pemain dari room
	h.LeaveRoom(cHost)
	rs.Room.Mu.RLock()
	if len(rs.Room.Players) != 1 || rs.Room.Players[0].SessionToken != "tok-guest" || !rs.Room.Players[0].IsHost {
		rs.Room.Mu.RUnlock()
		t.Fatalf("expected Guest to remain and become Host after Host LeaveRoom")
	}
	rs.Room.Mu.RUnlock()
}
