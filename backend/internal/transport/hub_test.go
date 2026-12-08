package transport

import "testing"

func TestReconnectBeforeOldClientClosesKeepsPlayerConnected(t *testing.T) {
	h := NewHub()
	code := h.CreateRoom(15, 4, false, 0)
	rs, ok := h.GetRoomSession(code)
	if !ok {
		t.Fatalf("expected room %s to exist", code)
	}

	c1 := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, c1, "Opak", "tok-1"); err != nil {
		t.Fatalf("first join failed: %v", err)
	}

	// Simulasi refresh/reconnect sebelum koneksi lama selesai ditutup di server
	c2 := NewClient(h, nil)
	if err := h.JoinOrReconnect(rs, c2, "Opak", "tok-1"); err != nil {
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
	if err := h.JoinOrReconnect(rs, c3, "Opak", "tok-1"); err != nil {
		t.Fatalf("rejoin after disconnect failed: %v", err)
	}

	rs.Room.Mu.RLock()
	reconnected := rs.Room.Players[0].Connected
	rs.Room.Mu.RUnlock()
	if !reconnected {
		t.Fatalf("expected player Connected=true after reconnecting")
	}
}
