<script lang="ts">
	import {
		AcceptInvitation,
		ActivityLog,
		BillingSettings,
		Devices,
		ForgotPassword,
		LinkedAccounts,
		NewTeam,
		Passkeys,
		PricingTable,
		ResetPassword,
		TeamInvitations,
		TeamMembers,
		TeamSettings,
		TeamSwitcher,
		TwoStep,
		TwoStepCode
	} from '@ternkit/tern/ui';

	// Demo data in the shapes the accounts and billing packages marshal. The
	// actions point at this page; a real app posts to its own.
	const sessions = [
		{ id: 's1', device: 'Safari on iPhone', ip: '203.0.113.7', createdAt: '2026-11-02T09:12:00Z', lastSeen: '2026-11-10T11:58:00Z', current: true },
		{ id: 's2', device: 'Firefox on Linux', ip: '198.51.100.23', createdAt: '2026-10-14T16:40:00Z', lastSeen: '2026-11-08T19:03:00Z', current: false }
	];
	const passkeys = [{ id: 'p1', name: 'iCloud Keychain', createdAt: '2026-09-01T10:00:00Z', lastUsed: '2026-11-09T08:30:00Z' }];
	const identities = [{ provider: 'github', email: 'ada@example.com', createdAt: '2026-08-20T12:00:00Z' }];
	const providers = [
		{ name: 'github', label: 'GitHub' },
		{ name: 'google', label: 'Google' }
	];
	const plans = [
		{ id: 'free', name: 'Free', description: 'For trying things out.', paid: false, intervals: [], limits: { projects: 1 }, features: ['Community support'] },
		{
			id: 'pro',
			name: 'Pro',
			description: 'For teams shipping every day.',
			paid: true,
			intervals: ['month', 'year'],
			amounts: { month: 1900, year: 19000 },
			currency: 'usd',
			limits: { projects: 20 },
			features: ['Preview deployments', 'Email support'],
			trialDays: 14,
			highlight: true
		}
	];
	const subscription = { plan: 'pro', status: 'active', interval: 'month', seats: 3, currentPeriodEnd: '2026-12-02T00:00:00Z', cancelAtPeriodEnd: false, trialEnd: null };
	const teams = [
		{ team: { id: 1, name: 'Acme' }, role: 'owner' },
		{ team: { id: 2, name: 'Side project' }, role: 'member' }
	];
	const members = [
		{ userId: 1, email: 'ada@example.com', name: 'Ada Lovelace', role: 'owner', joinedAt: '2026-01-05T10:00:00Z' },
		{ userId: 2, email: 'grace@example.com', name: 'Grace Hopper', role: 'admin', joinedAt: '2026-03-12T10:00:00Z' },
		{ userId: 3, email: 'alan@example.com', name: 'Alan Turing', role: 'member', joinedAt: '2026-06-30T10:00:00Z' }
	];
	const invitations = [
		{ id: 'i1', email: 'linus@example.com', role: 'member', invitedBy: 'Ada Lovelace', createdAt: '2026-11-08T10:00:00Z', expiresAt: '2026-11-15T10:00:00Z' }
	];
	const invitation = { teamName: 'Acme', email: 'linus@example.com', role: 'member', invitedBy: 'Ada Lovelace', expiresAt: '2026-11-15T10:00:00Z' };
	const entries = [
		{ id: 3, at: '2026-11-10T11:58:00Z', actor: 'Ada Lovelace', action: 'user.signed_in', target: '', ip: '203.0.113.7', device: 'Safari on iPhone' },
		{ id: 2, at: '2026-11-09T08:30:00Z', actor: 'Ada Lovelace', action: 'passkey.added', target: 'iCloud Keychain', ip: '203.0.113.7', device: 'Safari on iPhone' },
		{ id: 1, at: '2026-11-08T19:03:00Z', actor: 'Grace Hopper', action: 'user.sign_in_failed', target: '', ip: '198.51.100.23', device: 'Firefox on Linux' }
	];
</script>

<svelte:head><title>Account · Tern UI</title></svelte:head>

<h1>Account</h1>
<p class="lead">The account, team and billing blocks, with demo data.</p>

<div class="stack">
	<TeamSwitcher {teams} current={1} action="/account" newHref="/account" />
	<Devices {sessions} action="/account" othersAction="/account" />
	<Passkeys {passkeys} removeAction="/account" />
	<TwoStep enabled={true} codesLeft={8} offAction="/account" codesAction="/account" />
	<LinkedAccounts {identities} {providers} unlinkAction="/account" />
	<BillingSettings plan={plans[1]} {subscription} usage={[{ limit: 'projects', label: 'Projects', used: 7 }]} portalAction="/account" pricingHref="/account" />
	<PricingTable {plans} current="pro" action="/account" limitLabels={{ projects: '{n} projects' }} />
	<TeamMembers {members} me={1} role="owner" roleAction="/account" removeAction="/account" leaveAction="/account" />
	<TeamInvitations {invitations} role="owner" inviteAction="/account" cancelAction="/account" />
	<TeamSettings team={{ id: 1, name: 'Acme' }} role="owner" renameAction="/account" deleteAction="/account" />
	<ActivityLog {entries} showActor />
	<NewTeam level={2} action="/account" cancelHref="/account" />
	<AcceptInvitation level={2} {invitation} token="demo" email="linus@example.com" action="/account" />
	<ForgotPassword level={2} action="/account" signInHref="/auth/signin" />
	<ResetPassword level={2} token="demo" action="/account" />
	<TwoStepCode level={2} action="/account" signInHref="/auth/signin" />
</div>

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: 1.5rem;
	}
	.lead {
		color: var(--tern-muted);
	}
</style>
