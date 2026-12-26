package data

import (
	"log/slog"
	"strconv"

	"github.com/google/uuid"
)

type Player interface {
	GetUUID() uuid.UUID

	GetHealth() int
	DealDamage(damage int)
	GetVestID() int
}

type player struct {
	playerUUID uuid.UUID

	hitPoints int
	vestID    int
}

func NewPlayer(vest_id int) Player {
	p := &player{
		hitPoints: 1,
		vestID:    vest_id,
	}
	slog.Info("Created Player")
	return p
}

func (p *player) GetUUID() uuid.UUID {
	return p.playerUUID
}

func (p *player) DealDamage(damage int) {
	var old_hp = p.hitPoints
	p.hitPoints = max(p.hitPoints-damage, 0)
	slog.Debug("Reduced Hit Points: ", "old_hp", strconv.Itoa(old_hp), "new_hp", strconv.Itoa(p.hitPoints))
}

func (p *player) GetHealth() int {
	return p.hitPoints
}

func (p *player) GetVestID() int {
	return p.vestID
}
