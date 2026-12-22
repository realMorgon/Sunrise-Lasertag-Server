package data

import (
	"fmt"
	"strconv"
)

type Player interface {
	GetHealth() int
	DealDamage(damage int)
	GetVestID() int
}

type player struct {
	hitPoints int
	vestID    int
}

func NewPlayer(vest_id int) Player {
	p := &player{
		hitPoints: 1,
		vestID:    vest_id,
	}
	fmt.Println("Created Player")
	return p
}

func (p *player) DealDamage(damage int) {
	var old_hp = p.hitPoints
	p.hitPoints = max(p.hitPoints-damage, 0)
	fmt.Println("Reduced Hit Points from " + strconv.Itoa(old_hp) + " to " + strconv.Itoa(p.hitPoints))
}

func (p *player) GetHealth() int {
	return p.hitPoints
}

func (p *player) GetVestID() int {
	return p.vestID
}
