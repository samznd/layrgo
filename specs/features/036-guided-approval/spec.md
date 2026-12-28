# Guided mode: the person approves with one command

_Where this stands is in `state.yaml`: run `layrgo spec status 036-guided-approval`._

## Problem

The guided-mode skill tells the agent to record the person's approval, which Layrgo refuses without a terminal.

## Fix

The agent gives the person the command, says where to run it, and checks the approval was recorded.

## How to check

- **AC-1** The skill says the person approves, with the command to run and where
- **AC-2** layrgo update agents brings the change to an unedited project made with v2.3.0
