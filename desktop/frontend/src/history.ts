// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later
import type { TransactionView } from './bindings'
import { exactMinor } from './ledger.ts'

export interface HistoryPoint { date: string; value: number }
export interface HistoryResult { points: HistoryPoint[]; issue: string }

// Only chart complete, safely representable changes. Never substitute an
// outgoing amount for an unknown incoming amount. Opening balances are absent.
export function accountHistory(rows: TransactionView[], account: string): HistoryResult {
  const ordered = rows.filter(t => !account || t.account === account || (t.type === 'Transfer' && t.transferAccount === account))
    .sort((a,b) => a.time.localeCompare(b.time))
  const points: HistoryPoint[] = []
  let running = 0n
  const fail = (issue: string): HistoryResult => ({ points: [], issue })
  for (const t of ordered) {
    const outgoing = !account || t.account === account
    const incoming = !account || t.transferAccount === account
    if (t.type === 'Transfer') {
      if (outgoing) {
        if (exactMinor(t.amount) === null) return fail('Unsafe source amount.')
        running -= exactMinor(t.amount)!
      }
      if (incoming) {
        if (exactMinor(t.transferAmount) === null || exactMinor(t.transferAmount) === 0n) return fail('An incoming transfer has an unknown or unsafe receiving amount.')
        running += exactMinor(t.transferAmount)!
      }
    } else if (t.type === 'Income' || t.type === 'Expense') {
      if (exactMinor(t.amount) === null) return fail('Unsafe source amount.')
      running += exactMinor(t.amount)! * (t.type === 'Income' ? 1n : -1n)
    } else return fail('An unsupported transaction type prevents complete history.')
    if (running > BigInt(Number.MAX_SAFE_INTEGER) || running < BigInt(Number.MIN_SAFE_INTEGER)) return fail('Cumulative change exceeds safe chart precision.')
    points.push({ date: t.time, value: Number(running) })
  }
  return { points, issue: '' }
}
