# Transaction outcome reconciliation

When a broadcast response is lost, an application must not interpret a timeout
as evidence that execution failed. This opt-in helper autonomously queries the
original signed transaction hash, with a bounded observation policy.

1. Before broadcast, durably associate the exact signed transaction hash with
   the application operation ID and intended chain.
2. If the outcome becomes uncertain, call Observe with a deadline and a trusted
   read-only receipt lookup for that chain. The first query is immediate;
   subsequent absent observations increase the interval up to its cap.
3. Interpret Executed as a matching positive-height receipt with code zero;
   ExecutionFailed as a matching receipt with nonzero execution code; and
   Unresolved as insufficient evidence. Errors leave the outcome unresolved.

For example, a policy of 5 queries, a 1-second minimum interval, a 4-second
maximum interval and a 2-second query timeout admits at most five reads,
subject to a caller-provided overall deadline. Each missing receipt causes the
next wait to grow from one to two to four seconds. No write is attempted.

The caller supplies the chain-specific adapter and must ensure it distinguishes
receipt absence from transport, indexing and authorization failures. Use the
execution result, not a mempool CheckTx response. A hash match is not a
cryptographic inclusion proof; a trusted endpoint and correct chain context
are required. Absence can also be caused by pruning or disabled indexing.

This helper does not manage signing keys, rebroadcast, change account sequence,
submit replacements, or authorize another business operation. A failed receipt
can still incur fees. The caller owns durable idempotency, separate fee and
approval policy, and resolution of unresolved cases. There is no change to
consensus, application state, or existing SDK behavior.

Focused tests: go test -race ./client/tx/reconcile from the repository root.
