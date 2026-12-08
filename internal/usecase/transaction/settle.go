package transaction

import (
	"math/bits"
	"sort"
)

// maxExactSettleMembers bounds the exact search (2^n states). Beyond it,
// settle falls back to a single greedy pass, which is still at most n-1
// transfers.
const maxExactSettleMembers = 12

type transfer struct {
	from, to int // indexes into the balances slice
	amount   int64
}

// settle turns balances (positive: gets money back, negative: has to pay;
// they must sum to zero) into a list of transfers that settles everyone.
//
// The fewest transfers comes from splitting members into as many groups as
// possible whose balances cancel out on their own: a group of k members
// always needs exactly k-1 transfers, so every extra group saves one. For up
// to maxExactSettleMembers unsettled members the grouping is found exactly
// with a bitmask DP; each group is then settled greedily (biggest payer to
// biggest receiver), which keeps the list short and easy to follow.
func settle(balances []int64) []transfer {
	// only members who still have to pay or receive take part
	var open []int
	for i, b := range balances {
		if b != 0 {
			open = append(open, i)
		}
	}

	if len(open) == 0 {
		return nil
	}

	var transfers []transfer
	for _, group := range zeroSumGroups(balances, open) {
		transfers = append(transfers, settleGreedy(balances, group)...)
	}
	return transfers
}

// zeroSumGroups splits the open members into the largest possible number of
// groups whose balances each sum to zero.
func zeroSumGroups(balances []int64, open []int) [][]int {
	n := len(open)
	if n > maxExactSettleMembers {
		return [][]int{open}
	}

	full := 1<<n - 1

	// sum[mask]: total balance of the members in mask
	sum := make([]int64, full+1)
	for mask := 1; mask <= full; mask++ {
		i := bits.TrailingZeros(uint(mask))
		sum[mask] = sum[mask&(mask-1)] + balances[open[i]]
	}

	// best[mask]: most zero-sum groups that can be formed from mask, when its
	// members are added one at a time and a group closes whenever the running
	// sum returns to zero
	best := make([]int, full+1)
	for mask := 1; mask <= full; mask++ {
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 && best[mask^(1<<i)] > best[mask] {
				best[mask] = best[mask^(1<<i)]
			}
		}
		if sum[mask] == 0 {
			best[mask]++
		}
	}

	// walk back from the full set to recover the order members were added in
	order := make([]int, n)
	mask := full
	for pos := n - 1; pos >= 0; pos-- {
		target := best[mask]
		if sum[mask] == 0 {
			target--
		}
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 && best[mask^(1<<i)] == target {
				order[pos] = open[i]
				mask ^= 1 << i
				break
			}
		}
	}

	// cut the order wherever the running sum is back to zero
	var (
		groups  [][]int
		current []int
		running int64
	)
	for _, idx := range order {
		current = append(current, idx)
		running += balances[idx]
		if running == 0 {
			groups = append(groups, current)
			current = nil
		}
	}
	if len(current) > 0 { // only if balances did not sum to zero
		groups = append(groups, current)
	}
	return groups
}

// settleGreedy settles one group by repeatedly matching the biggest payer
// with the biggest receiver, giving at most len(group)-1 transfers.
func settleGreedy(balances []int64, group []int) []transfer {
	type party struct {
		idx    int
		amount int64
	}

	var payers, receivers []party
	for _, idx := range group {
		switch b := balances[idx]; {
		case b < 0:
			payers = append(payers, party{idx, -b})
		case b > 0:
			receivers = append(receivers, party{idx, b})
		}
	}

	byAmount := func(p []party) func(i, j int) bool {
		return func(i, j int) bool {
			if p[i].amount != p[j].amount {
				return p[i].amount > p[j].amount
			}
			return p[i].idx < p[j].idx
		}
	}
	sort.Slice(payers, byAmount(payers))
	sort.Slice(receivers, byAmount(receivers))

	var transfers []transfer
	for p, r := 0, 0; p < len(payers) && r < len(receivers); {
		amount := min(payers[p].amount, receivers[r].amount)
		transfers = append(transfers, transfer{
			from:   payers[p].idx,
			to:     receivers[r].idx,
			amount: amount,
		})

		payers[p].amount -= amount
		receivers[r].amount -= amount
		if payers[p].amount == 0 {
			p++
		}
		if receivers[r].amount == 0 {
			r++
		}
	}
	return transfers
}
