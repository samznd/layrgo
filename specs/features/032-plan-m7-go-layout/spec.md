# M7 plan: the backend on the Standard Go Project Layout

_Where this stands is in `state.yaml`: run `layrgo spec status 032-plan-m7-go-layout`._

## Problem

The M7 plan didn't say how the backend is laid out or how several services fit, and the README no longer credits the Go layout the backend follows.

## Fix

Add the backend section on the Standard Go Project Layout, change the several-services decision to an executable per service under cmd/, add two decisions, and restore the acknowledgment, with bulletproof-react's.

## How to check

- **AC-1** The plan maps each Standard Go Project Layout directory to what the backend has or gets
- **AC-2** The README's acknowledgments credit the Standard Go Project Layout and bulletproof-react
