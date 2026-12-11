package persona

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"whatsupbot/internal/constant"
)

// Picker picks a reply variant from a persona's pools, avoiding the variant the same chat saw last.
type Picker struct {
	mu   sync.Mutex
	rng  *rand.Rand
	last map[string]int
}

func NewPicker() *Picker {
	randSource := rand.NewPCG(rand.Uint64(), rand.Uint64())
	return &Picker{
		rng:  rand.New(randSource),
		last: make(map[string]int),
	}
}

func poolKey(jid string, persona *Persona, pool string) string {
	return fmt.Sprintf("%s:%s:%s", jid, persona.ID, pool)
}

// Pick returns the error reply for errCode in the voice of personaID (an unknown ID uses the default persona). A persona missing errCode falls back to the default persona's pool.
func (p *Picker) Pick(jid string, errCode *constant.ErrCode, personaID string) string {
	if errCode == nil {
		return ""
	}

	persona := Get(personaID)
	pool, found := persona.Errors[errCode.Code]
	if !found {
		persona = Default()
		if pool, found = persona.Errors[errCode.Code]; !found {
			return ""
		}
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	idx := p.pickIndex(poolKey(jid, persona, fmt.Sprint(errCode.Code)), len(pool.Messages))

	return fmt.Sprintf("%s %s", pool.Emoji, pool.Messages[idx])
}

// PickAck returns the persona's acknowledgement for a queued record, or "" when the persona has none (the pending reaction already shows it was received).
func (p *Picker) PickAck(jid string, personaID string) string {
	persona := Get(personaID)
	if len(persona.Acks) == 0 {
		return ""
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	return persona.Acks[p.pickIndex(poolKey(jid, persona, "ack"), len(persona.Acks))]
}

// PickDeleted returns the persona's reply once a transaction is deleted.
func (p *Picker) PickDeleted(jid string, personaID string) string {
	persona := Get(personaID)
	if len(persona.Deleted) == 0 {
		persona = Default()
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	return persona.Deleted[p.pickIndex(poolKey(jid, persona, "deleted"), len(persona.Deleted))]
}

// pickIndex picks a random index in [0, size), skipping the one last picked for poolKey. Callers must hold mu.
func (p *Picker) pickIndex(poolKey string, size int) int {
	idx := 0

	if size > 1 {
		if last, seen := p.last[poolKey]; seen && last < size {
			// Pick from the other n-1 variants.
			idx = p.rng.IntN(size - 1)
			if idx >= last {
				idx++
			}
		} else {
			idx = p.rng.IntN(size)
		}
	}

	p.last[poolKey] = idx

	return idx
}
