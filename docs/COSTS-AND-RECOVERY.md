# Costs, evidence, and recovery

Usage keeps **upstream-reported**, **estimated**, and **reserved** micro-USD
amounts separate. One USD is 1,000,000 micro-USD. Provider credits are a separate
unit. `unsettled_attempts` means the final charge for those requests is unknown;
an empty or zero reported amount is not proof that no charge occurred.

The last line of a result says "about" when the amount comes from reported credits or
tokens and the price in the settings. It says "at most" when a service reported neither a
cost nor anything that has a price: the call then counts as the most it can cost.

Server budgets depend on administrator-declared operation ceilings. Review them
against the actual provider and proxy contract. They are not a replacement for
the provider's billing records, and the server cannot account for unrelated
clients using the same upstream account.

A search or read that a service refuses with 401, 402, 403, or 429 is
recorded as zero cost. After a timeout or a server error the charge is unknown: its ceiling
stays reserved, and the next service is asked within the same task budget.

Sources keep their discovery attribution. A search snippet, a fetched page, and
a model summary are different kinds of evidence. Several engines returning the
same page does not verify that page's claims. Generated citations still need
review for semantic support.

Before submitting work, the CLI saves a private pending record. If the response
is lost, it sends the same request with the same key up to two more times. If that
fails too, follow the reported `pending resume` command, which also reuses the
original request and key. Accepted records retain the run ID and remove the local query
body. Unacknowledged request bodies expire after 24 hours and are removed during
pending cleanup. Do not issue a fresh search as a substitute for recovering an
ambiguous submission unless you intend to create another run.

Server recovery preserves uncertain upstream attempts instead of blindly
replaying potentially billed work. Cancellation stops later steps and attempts
to interrupt active requests; it cannot guarantee a refund.
