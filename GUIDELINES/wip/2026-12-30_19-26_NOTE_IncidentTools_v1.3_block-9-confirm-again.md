# NOTE IncidentTools v1.3: block 9 confirm again

Where Block 9 differs from the plan's text, and what it leaves open.

## Decisions

- **Mail.D49-A** (the owner, 2026-12-30):
  at "confirm again", and at a restore that sets addresses back,
  the confirmed address is also kept as the address before for 7 days.
  It receives the security notices and never a reset.
  Its replacement is a normal one, with the notice and the release link;
  confirming it again ends that entry.
  This replaces what items 1, 2, 6 and 7 of Block 9 say about no notice
  to an address until it is confirmed.
  Item 4 stands: the step sends no mail.
- **D29-A:** the address before keeps its days at the step.
  D29 was asked on 2026-12-30, A to keep it, B to end it at the step;
  Mail.D49-A settles it.

## Deviations

From the two security reviews and Mail.D49-A:

- Where another address waits, that one stays
  and the confirmed one becomes the address before (item 1: "the verified one goes").
- The count for an unconfirmed address starts anew at the step and at such a restore.
- The security notices an account sends an address that was set back
  do not count toward that share.
- A provider's address that its user typed again waits for its link alone,
  also after the step and after the same address is set again.
- `massimo user added` lists the step, as one of the audited actions it names.
- The step cancels the reset mails and the requests to a manager,
  but no security notice to an address that still receives them.

## Open points

Known and left:

- Setting a different address and then the old one again
  ends the wait for the link alone: a provider can then confirm it.
- A restore across a change of the box's key may hold a verification link back for a day.
- Where an older address before still lasts, it keeps its place (D28-D),
  and the confirmed one gets no notice and leaves no trace when replaced.
