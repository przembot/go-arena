package game

import (
	"testing"
	"time"
)

func newTestLoop() *Loop {
	return NewLoop(NewHub())
}

// ── applyMove ─────────────────────────────────────────────────────────────────

func TestApplyMove_MovesForward(t *testing.T) {
	p := &Player{X: 100, Y: 100}
	applyMove(p, pendingMove{dx: 1, dy: 0, angle: 0})
	if p.X != 100+PlayerSpeed {
		t.Errorf("expected X=%v, got %v", 100+PlayerSpeed, p.X)
	}
}

func TestApplyMove_ClampLeft(t *testing.T) {
	p := &Player{X: 0, Y: 100}
	applyMove(p, pendingMove{dx: -1, dy: 0})
	half := float64(PlayerSize) / 2
	if p.X != half {
		t.Errorf("expected X clamped to %v, got %v", half, p.X)
	}
}

func TestApplyMove_ClampRight(t *testing.T) {
	p := &Player{X: ArenaWidth, Y: 100}
	applyMove(p, pendingMove{dx: 1, dy: 0})
	want := float64(ArenaWidth) - float64(PlayerSize)/2
	if p.X != want {
		t.Errorf("expected X clamped to %v, got %v", want, p.X)
	}
}

func TestApplyMove_ClampTop(t *testing.T) {
	p := &Player{X: 100, Y: 0}
	applyMove(p, pendingMove{dx: 0, dy: -1})
	half := float64(PlayerSize) / 2
	if p.Y != half {
		t.Errorf("expected Y clamped to %v, got %v", half, p.Y)
	}
}

func TestApplyMove_ClampBottom(t *testing.T) {
	p := &Player{X: 100, Y: ArenaHeight}
	applyMove(p, pendingMove{dx: 0, dy: 1})
	want := float64(ArenaHeight) - float64(PlayerSize)/2
	if p.Y != want {
		t.Errorf("expected Y clamped to %v, got %v", want, p.Y)
	}
}

func TestApplyMove_SetsAngle(t *testing.T) {
	p := &Player{X: 100, Y: 100}
	applyMove(p, pendingMove{angle: 1.23})
	if p.Angle != 1.23 {
		t.Errorf("expected Angle=1.23, got %v", p.Angle)
	}
}

// ── resolvePlayerCollisions ───────────────────────────────────────────────────

func TestResolveCollisions_RevertsMovedPlayer(t *testing.T) {
	l := newTestLoop()
	// two players overlapping (PlayerSize=24, so any distance < 24 counts)
	l.players["a"] = &Player{ID: "a", X: 100, Y: 100}
	l.players["b"] = &Player{ID: "b", X: 110, Y: 100}

	moved := map[string]bool{"a": true}
	oldPos := map[string][2]float64{"a": {200, 100}}

	l.resolvePlayerCollisions(moved, oldPos)

	if l.players["a"].X != 200 {
		t.Errorf("expected a reverted to X=200, got %v", l.players["a"].X)
	}
}

func TestResolveCollisions_DeadPlayersIgnored(t *testing.T) {
	l := newTestLoop()
	l.players["a"] = &Player{ID: "a", X: 100, Y: 100, Dead: true}
	l.players["b"] = &Player{ID: "b", X: 110, Y: 100}

	moved := map[string]bool{"b": true}
	oldPos := map[string][2]float64{"b": {300, 100}}

	l.resolvePlayerCollisions(moved, oldPos)

	// b should not be reverted — a is dead and excluded from collision
	if l.players["b"].X != 110 {
		t.Errorf("expected b to stay at X=110, got %v", l.players["b"].X)
	}
}

// ── tickProjectiles ───────────────────────────────────────────────────────────

func TestTickProjectiles_RemovesOutOfBounds(t *testing.T) {
	l := newTestLoop()
	l.projectiles["p1"] = &Projectile{ID: "p1", X: -100, Y: 400, DX: -10, DY: 0}
	l.tickProjectiles()
	if _, ok := l.projectiles["p1"]; ok {
		t.Error("out-of-bounds projectile should be removed")
	}
}

func TestTickProjectiles_MovesProjectile(t *testing.T) {
	l := newTestLoop()
	l.projectiles["p1"] = &Projectile{ID: "p1", X: 400, Y: 400, DX: 5, DY: 3}
	l.tickProjectiles()
	p := l.projectiles["p1"]
	if p.X != 405 || p.Y != 403 {
		t.Errorf("expected (405,403), got (%v,%v)", p.X, p.Y)
	}
}

func TestTickProjectiles_HitReducesHP(t *testing.T) {
	l := newTestLoop()
	l.players["victim"]  = &Player{ID: "victim", X: 200, Y: 200, HP: 3}
	l.players["shooter"] = &Player{ID: "shooter", X: 500, Y: 500, HP: 3}
	l.projectiles["p1"]  = &Projectile{ID: "p1", OwnerID: "shooter", X: 200, Y: 200}

	l.tickProjectiles()

	if l.players["victim"].HP != 2 {
		t.Errorf("expected victim HP=2, got %v", l.players["victim"].HP)
	}
}

func TestTickProjectiles_HitIncreasesShooterScore(t *testing.T) {
	l := newTestLoop()
	l.players["victim"]  = &Player{ID: "victim", X: 200, Y: 200, HP: 3}
	l.players["shooter"] = &Player{ID: "shooter", X: 500, Y: 500, Score: 0}
	l.projectiles["p1"]  = &Projectile{ID: "p1", OwnerID: "shooter", X: 200, Y: 200}

	l.tickProjectiles()

	if l.players["shooter"].Score != 1 {
		t.Errorf("expected shooter Score=1, got %v", l.players["shooter"].Score)
	}
}

func TestTickProjectiles_HitRemovesProjectile(t *testing.T) {
	l := newTestLoop()
	l.players["victim"]  = &Player{ID: "victim", X: 200, Y: 200, HP: 3}
	l.players["shooter"] = &Player{ID: "shooter", X: 500, Y: 500}
	l.projectiles["p1"]  = &Projectile{ID: "p1", OwnerID: "shooter", X: 200, Y: 200}

	l.tickProjectiles()

	if _, ok := l.projectiles["p1"]; ok {
		t.Error("projectile should be removed after hit")
	}
}

func TestTickProjectiles_NoFriendlyFire(t *testing.T) {
	l := newTestLoop()
	l.players["shooter"] = &Player{ID: "shooter", X: 200, Y: 200, HP: 3}
	l.projectiles["p1"]  = &Projectile{ID: "p1", OwnerID: "shooter", X: 200, Y: 200}

	l.tickProjectiles()

	if l.players["shooter"].HP != 3 {
		t.Error("shooter should not take friendly fire damage")
	}
}

func TestTickProjectiles_DeadPlayerNotHit(t *testing.T) {
	l := newTestLoop()
	l.players["victim"]  = &Player{ID: "victim", X: 200, Y: 200, HP: 1, Dead: true}
	l.players["shooter"] = &Player{ID: "shooter", X: 500, Y: 500}
	l.projectiles["p1"]  = &Projectile{ID: "p1", OwnerID: "shooter", X: 200, Y: 200}

	l.tickProjectiles()

	if l.players["victim"].HP != 1 {
		t.Error("dead player should not take damage")
	}
}

func TestTickProjectiles_KillSetsDeadFlag(t *testing.T) {
	l := newTestLoop()
	l.players["victim"]  = &Player{ID: "victim", X: 200, Y: 200, HP: 1}
	l.players["shooter"] = &Player{ID: "shooter", X: 500, Y: 500}
	l.projectiles["p1"]  = &Projectile{ID: "p1", OwnerID: "shooter", X: 200, Y: 200}

	l.tickProjectiles()

	v := l.players["victim"]
	if !v.Dead {
		t.Error("expected victim to be marked dead")
	}
	if v.HP != 0 {
		t.Errorf("expected HP=0, got %v", v.HP)
	}
	if v.RespawnAt == 0 {
		t.Error("expected RespawnAt to be set")
	}
}

// ── tickRespawns ──────────────────────────────────────────────────────────────

func TestTickRespawns_RespawnsAfterDelay(t *testing.T) {
	l := newTestLoop()
	l.players["p"] = &Player{
		ID: "p", Dead: true, HP: 0,
		RespawnAt: time.Now().Add(-time.Millisecond).UnixMilli(),
	}

	l.tickRespawns()

	p := l.players["p"]
	if p.Dead {
		t.Error("expected player to be alive after respawn")
	}
	if p.HP != StartingHP {
		t.Errorf("expected HP=%v after respawn, got %v", StartingHP, p.HP)
	}
	if p.RespawnAt != 0 {
		t.Error("expected RespawnAt to be cleared")
	}
}

func TestTickRespawns_DoesNotRespawnEarly(t *testing.T) {
	l := newTestLoop()
	l.players["p"] = &Player{
		ID: "p", Dead: true, HP: 0,
		RespawnAt: time.Now().Add(10 * time.Second).UnixMilli(),
	}

	l.tickRespawns()

	if !l.players["p"].Dead {
		t.Error("player should still be dead before respawn time")
	}
}

// ── shoot ─────────────────────────────────────────────────────────────────────

func TestShoot_CreatesProjectile(t *testing.T) {
	l := newTestLoop()
	p := &Player{ID: "p", X: 400, Y: 400, Angle: 0}
	l.players["p"] = p

	l.shoot(p)

	if len(l.projectiles) != 1 {
		t.Errorf("expected 1 projectile, got %v", len(l.projectiles))
	}
}

func TestShoot_CooldownBlocksSecondShot(t *testing.T) {
	l := newTestLoop()
	p := &Player{ID: "p", X: 400, Y: 400}
	l.players["p"] = p

	l.shoot(p)
	l.shoot(p) // should be ignored

	if len(l.projectiles) != 1 {
		t.Errorf("expected 1 projectile during cooldown, got %v", len(l.projectiles))
	}
}

func TestShoot_AllowedAfterCooldown(t *testing.T) {
	l := newTestLoop()
	p := &Player{ID: "p", X: 400, Y: 400}
	l.players["p"] = p

	l.shoot(p)
	l.lastShot["p"] = time.Now().Add(-ShootCooldown - time.Millisecond)
	l.shoot(p)

	if len(l.projectiles) != 2 {
		t.Errorf("expected 2 projectiles after cooldown, got %v", len(l.projectiles))
	}
}
