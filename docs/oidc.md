# Signing in through an OpenID Connect provider

Massimo's users may sign in through an OpenID Connect provider beside their password:
a Nextcloud, Google, Microsoft, Authentik or Keycloak account.
The provider says who signed in; Massimo decides what that user may do,
by the user's role, as for a password.
How the sign-in works, route by route, is in [api-v1.md](api-v1.md),
"Sign-in through OpenID Connect";
the tables are in [store.md](store.md), section 6.

## What to register at the provider

Massimo signs in as a confidential client with the authorization code flow and PKCE.
At the provider, create a client (an "application",
an "OAuth client") of the web kind, confidential, with:

- **the redirect URI** that System settings → Sign-in providers shows:
  the address the web UI is opened at, plus `api/v1/login/oidc/callback`,
  for example `https://massimo.example.com/api/v1/login/oidc/callback`.
  Register every address users open the page at, each with its callback;
  the provider sends nobody to an address it does not know.
- **the scopes** `openid email profile`, Massimo's default.

The provider then names a **client ID** and a **client secret**,
and its **issuer**: the URL its discovery document is under,
`<issuer>/.well-known/openid-configuration`, over `https`.
Massimo reads that document when an enabled provider is saved:
a provider not reached,
or one that calls itself by another issuer, is not saved,
and the page says what the document names.
An issuer typed with a trailing slash too many or too few
is kept as the document writes it, which the sign-in compares exactly.

## Adding it in Massimo

As the owner (the capability `auth`),
System settings → Sign-in providers → the card's menu ⋯ → **Add a provider…**:
a key (`nextcloud`), the name on the button (`Nextcloud`), the issuer,
the client ID and the client secret.
The secret is written only; the page never shows it again.
Massimo keeps it sealed with a key derived from `identity.key` beside the store,
so that a copy of `massimo.db` alone does not hold it;
where that key is lost, the provider says so and the secret is entered again.
The provider's button then shows on the sign-in card.
The same through the API is `POST /api/v1/providers`.
Adding or changing a provider asks for your password again
where you have not entered it in the last 5 minutes,
since a provider is a way in (docs/api-v1.md, "The password asked again");
switching one off does not, nor does the server's first one,
while it has never had a password or a provider's account.

## Who may sign in

A sign-in through a provider finds its user in one of three ways,
in this order:

1. **The provider's account is known**:
   the user it was bound to before, by the provider's subject (`sub`),
   which never changes.
2. **An e-mail or a user ID assigned**:
   in System settings → Users,
   a user's **Sign-in through providers** takes a provider,
   and either an e-mail or the user ID at the provider.
   - A **user ID** is the provider's subject (`sub`) itself:
     the account is bound at once, and no e-mail is needed.
     Nextcloud's user ID is the login name; Google's is a number.
   - An **e-mail** binds the account to the user at its first sign-in,
     which is then found by the subject alone.
     The provider must send the e-mail and say it is verified (`email_verified`),
     else it does not bind.
     Only the account's one primary e-mail is sent;
     a second address never matches.
   - **Linked by the user**:
     a signed-in user links its own account in My profile → **Linked accounts**,
     **Link Nextcloud**, by signing in there once
     (where the user has an account there already, it is the account's **⋯** →
     **Link Nextcloud again**).
     My profile then shows the account that came back,
     so that one signed in at Nextcloud with another account sees it,
     and **Link** binds it, replacing the user's other link at that provider.
     An account another user has is refused.
3. **Users created**:
   where the provider's **Create users who sign in** is on,
   an account with a verified e-mail of the domains named (any where none are)
   becomes a new user with the role chosen (`viewer` by default),
   which may hold no administrative capability.
   It is off by default.
   The user's name is made of the provider's user name or of the e-mail.
   Where System settings → Users, **Login names of new users**, asks an
   e-mail address, the name is the verified e-mail itself,
   and no user is made while that name is taken or where it is no address.
   Its domain is not looked up, also where the setting asks one that takes
   mail: the provider has verified the mailbox.

A user who signs in for the first time with a one-time code,
a guest's invitation among them,
can also link an account at a provider on the step that asks a password:
no password is set, and the account signs in from then on
(docs/api-v1.md, "A provider at the password step").
The account must be in an allowed group and be nobody else's.
It replaces the user's other account at that provider, if there is one,
which the page shows before the link.
It needs nothing more at the provider than a sign-in does.

Anyone else comes back to the sign-in card,
which says, under the providers' buttons, why:
the account is not known on this server,
the provider sent no e-mail,
or it did not mark the e-mail verified.
The log has a warning with the provider, the account and that reason.

At each sign-in, an e-mail the provider says is verified
also becomes the user's confirmed e-mail address where the user has none,
and confirms the same address where it waits (AP Mail v1.0, Block 6);
it never replaces an address the user has.
An address that was removed, by the user or by a manager, stays removed:
the provider fills in nothing until one is set again in Massimo,
and then confirms that one where it is the same.
An address confirmed by a provider stands on the linked account it came through.
An action after which that account vouches no more asks whether the address goes:

- **Removing the linked account**, or linking another in its place:
  a switch in the question, on by default.
- **Changing the provider** (switching the switch below off,
  another issuer or client id) **or removing it**:
  a switch for all the addresses it confirmed, off by default.

An address that goes is removed as any: it receives the security mails for 7 days,
and the account has none.
An address that stays counts as the user's own.
It was never proved by a link mailed to it,
so a password reset by mail to it waits a day from that moment,
and the user is told both.
An earlier address that still receives the security mails
keeps its 7 days whatever is switched.
Linking an account that could give you your first address,
at a provider whose word on addresses counts,
takes your password itself, however recently you entered it.
An address that stays counts as the user's own from then on.
It is the user's own already where the user has since confirmed it by a mailed link
or set it again with the password; nothing is asked then.
The provider's switch **Its confirmed e-mail address counts as the user's**
(`email_counts`) turns that off, for a provider whose word on addresses is not trusted.
It is on for a new provider and, at the upgrade that brings it,
for every provider set up before.
A provider that marks an address verified without having checked it
(one a person typed into a profile there, say)
thus gives that address to the user who signs in with it:
whoever reads it then receives what the server mails that user.
Turn the switch off for such a provider before its users sign in again.
The address is taken once the sign-in's session is made.
A user who has a second factor gets it only
where the sign-in through the provider asks for the factor's code.
A user whose role needs a factor and whose session is limited gets none,
and unlocking the session later does not fetch it:
such a user gives the address in My profile.

Massimo reads the claims from the `id_token`,
and from the provider's userinfo endpoint where its discovery document names one,
for what the `id_token` lacks.
A disabled or expired user is refused as with a password.

## Groups

A provider may admit only the accounts in some of its groups:
its **Allowed groups**, any where none are named.
An account in none of them neither signs in nor links,
even where it was linked before,
so that taking it out of the group at the provider takes it out of Massimo too;
the card says why.
Massimo reads the groups from the claim **Groups claim**, `groups` by default,
in the `id_token` or from the userinfo, as a list of names or one name;
each linked account shows its groups in My profile and on the user's card.
The provider must be asked for them:

- **Nextcloud**:
  add the scope `groups` to the provider's scopes in Massimo;
  the claim `groups` lists the group IDs.
- **Keycloak**:
  a "Group Membership" mapper on the client, claim name `groups`.
- **Microsoft Entra ID**:
  the token configuration's groups claim, which lists the groups' object IDs:
  name those in Massimo.
- **Google** sends no groups; its e-mail domains are the provider's
  **Their e-mail domains** for users it creates.

Groups do not set a user's role.

## Nextcloud

Nextcloud is a provider with its app **OpenID Connect Provider** (`oidc`).
In Administration settings → Security → OpenID Connect clients,
add a client named `Massimo` with the redirect URI above,
of the type confidential;
Nextcloud shows its client ID and secret.
The issuer is Nextcloud's address, such as `https://cloud.example.com`,
without a trailing slash, as its discovery document writes it;
the web server must answer `/.well-known/openid-configuration`
as the app's documentation describes.
Since its version 2.0 the app puts the e-mail and the profile into the `id_token`
only where the client asks for them, or its admin setting says so;
Massimo reads them from its userinfo endpoint.
Where the e-mail still does not bind (the log says `unverified` or `noemail`),
assign the user's Nextcloud login name as the user ID instead.

## Google and Microsoft

- **Google**:
  in the Google Cloud console,
  an OAuth client of the type "Web application" with the redirect URI;
  the issuer is `https://accounts.google.com`.
- **Microsoft Entra ID**:
  an app registration with a web redirect URI and a client secret;
  the issuer is `https://login.microsoftonline.com/<tenant id>/v2.0`.

## What Massimo does not do

- **Sign out at the provider**:
  Sign out ends Massimo's session only.
- **The app**:
  the Android app shows no provider button yet,
  since the providers refuse a sign-in inside an app's page.
- **Check the `id_token`'s signature**:
  Massimo receives it straight from the provider's token endpoint over TLS,
  which OpenID Connect allows in place of the signature, and checks its issuer,
  audience, expiry and nonce.
