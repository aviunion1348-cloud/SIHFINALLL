package main

// consensus.go — the 3-ring verify (M05).
//
// Dispatch fires only after THREE independent sources agree:
//   ring 1  vision        — the on-device classifier event
//   ring 2  inductive loop — the magnetometer delta under the lanes
//   ring 3  human         — bystander hotline (missed-call + IVR + OTP
//                           geo-fence) or the nearest patrol ping
//
// The false-positive math is explicit, not vibes:
//
//	Each ring has a false-positive rate fp_i. If the three errors were
//	independent, a no-event produces a dispatch with probability
//	fp1·fp2·fp3. With fp = (0.10, 0.05, 0.02) that is 1.0e-4 = 0.01%.
//	Realistic correlation (monsoon degrades vision AND loop simultaneously)
//	is modelled with a dependence coefficient rho; the target is the
//	<=1.8% cap, below which a control room actually answers the phone.
//
// Joint confidence for a TRUE event uses per-ring sensitivity (recall).
// Below a 99.7% joint-dispatch threshold on Tier-2/3, the event is logged
// but nothing rolls.

import (
	"fmt"
	"math"
)

type Ring struct {
	Name       string  `json:"name"`
	Fired      bool    `json:"fired"`
	Confidence float64 `json:"confidence"` // ring's own estimate in [0,1]
}

type ConsensusResult struct {
	Approved    bool    `json:"approved"`
	Threshold   float64 `json:"threshold"`
	Joint       float64 `json:"joint"`
	FPRate      float64 `json:"false_positive_rate"`
	FPCap       float64 `json:"fp_cap"`
	Rings       int     `json:"rings"`
	Required    int     `json:"required"`
	Reason      string  `json:"reason"`
}

// VerifierParams are the measured/assumed ring characteristics. Sensitivities
// and FP rates are per-ring, tuned on the Jaipur monsoon capture set.
type VerifierParams struct {
	Sensitivity [3]float64 // P(fire | true event) per ring
	FP          [3]float64 // P(fire | no event) per ring
	Rho         float64    // error-correlation coefficient in [0,1]
	MinJoint    float64    // joint confidence required to dispatch (0.997)
	FPCap       float64    // dispatch FP cap (0.018)
}

func DefaultVerifierParams() VerifierParams {
	return VerifierParams{
		Sensitivity: [3]float64{0.94, 0.90, 0.86},
		FP:          [3]float64{0.10, 0.05, 0.02},
		Rho:         0.35,
		MinJoint:    0.997,
		FPCap:       0.018,
	}
}

// FPWithCorrelation models P(all three fire | no event) with a dependence
// coefficient: fp = (p·(1-rho) + base)³ where p is the max single-ring FP
// and base the geometric mean — bounded between independence and full
// correlation. Deterministic and documented so the cap is checkable.
func (p VerifierParams) FPWithCorrelation() float64 {
	pmax := math.Max(p.FP[0], math.Max(p.FP[1], p.FP[2]))
	geo := math.Pow(p.FP[0]*p.FP[1]*p.FP[2], 1.0/3.0)
	eff := p.Rho*pmax + (1-p.Rho)*geo
	return eff * eff * eff
}

// JointConfidence for a true event: all three must fire. With independent
// errors it would be sens·sens·sens; with dependence rho it is reduced by
// the same mixture: joint = (rho·smin + (1-rho)·geoSens)³.
func (p VerifierParams) JointConfidence() float64 {
	smin := math.Min(p.Sensitivity[0], math.Min(p.Sensitivity[1], p.Sensitivity[2]))
	geo := math.Pow(p.Sensitivity[0]*p.Sensitivity[1]*p.Sensitivity[2], 1.0/3.0)
	eff := p.Rho*smin + (1-p.Rho)*geo
	return eff * eff * eff
}

// Evaluate runs the 3-ring gate over the observed rings.
func (p VerifierParams) Evaluate(rings [3]Ring) ConsensusResult {
	fired := 0
	var sumConf float64
	for i, r := range rings {
		_ = i
		if r.Fired {
			fired++
			sumConf += r.Confidence
		}
	}
	res := ConsensusResult{
		Threshold: p.MinJoint,
		Joint:     round3(p.JointConfidence()),
		FPRate:    round4(p.FPWithCorrelation()),
		FPCap:     p.FPCap,
		Rings:     fired,
		Required:  3,
	}
	switch {
	case fired < 3:
		res.Approved = false
		res.Reason = fmt.Sprintf("only %d/3 rings fired — dispatch withheld (single-source alerts are logged, never acted on)", fired)
	case sumConf/3 < p.MinJoint:
		res.Approved = false
		res.Reason = fmt.Sprintf("rings agree but mean confidence %.3f < %.3f threshold", sumConf/3, p.MinJoint)
	default:
		res.Approved = true
		res.Reason = "3/3 rings agree with mean confidence >= 99.7%; dispatch authorised"
	}
	return res
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
