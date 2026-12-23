<script lang="ts">
	import { onMount } from 'svelte';

	type InstallEvent = Event & { prompt: () => Promise<void>; userChoice: Promise<{ outcome: string }> };

	const DISMISS_KEY = 'admin-install-dismissed';

	let deferred = $state<InstallEvent | null>(null);
	let visible = $state(false);
	let ios = $state(false);

	onMount(() => {
		const standalone =
			window.matchMedia('(display-mode: standalone)').matches ||
			(window.navigator as Navigator & { standalone?: boolean }).standalone === true;
		if (standalone || localStorage.getItem(DISMISS_KEY) === '1') return;

		// iOS Safari never fires beforeinstallprompt; show manual steps instead.
		const isIos = /iphone|ipad|ipod/i.test(navigator.userAgent);
		if (isIos) {
			ios = true;
			visible = true;
		}

		const onPrompt = (event: Event) => {
			event.preventDefault();
			deferred = event as InstallEvent;
			visible = true;
		};
		const onInstalled = () => {
			visible = false;
			deferred = null;
		};

		window.addEventListener('beforeinstallprompt', onPrompt);
		window.addEventListener('appinstalled', onInstalled);
		return () => {
			window.removeEventListener('beforeinstallprompt', onPrompt);
			window.removeEventListener('appinstalled', onInstalled);
		};
	});

	async function install() {
		if (!deferred) return;
		await deferred.prompt();
		await deferred.userChoice;
		deferred = null;
		visible = false;
	}

	function dismiss() {
		visible = false;
		try {
			localStorage.setItem(DISMISS_KEY, '1');
		} catch {}
	}
</script>

{#if visible}
	<div class="ed-well p-5 mb-6 flex flex-wrap items-center gap-4">
		<img
			src="/admin/icons/icon-192.png"
			alt=""
			width="48"
			height="48"
			class="rounded-[var(--radius-card)] shrink-0"
		/>
		<div class="flex-1 min-w-[12rem] space-y-0.5">
			<p class="text-base font-display font-semibold text-ink">Pasang di layar utama</p>
			{#if ios}
				<p class="text-sm text-muted">
					Ketuk <i class="fa-solid fa-arrow-up-from-bracket mx-0.5" aria-hidden="true"></i> Bagikan,
					lalu pilih <strong class="text-ink">Tambah ke Layar Utama</strong>.
				</p>
			{:else}
				<p class="text-sm text-muted">Buka panel admin lebih cepat, tanpa membuka browser.</p>
			{/if}
		</div>
		<div class="flex flex-wrap gap-2 md:ml-auto">
			{#if !ios}
				<button type="button" class="ed-btn-primary min-h-11 px-3 text-xs gap-1.5" onclick={install}>
					<i class="fa-solid fa-download" aria-hidden="true"></i>
					<span>Pasang aplikasi</span>
				</button>
			{/if}
			<button type="button" class="ed-btn-secondary min-h-11 px-3 text-xs gap-1.5" onclick={dismiss}>
				<i class="fa-solid fa-xmark" aria-hidden="true"></i>
				<span>Tutup</span>
			</button>
		</div>
	</div>
{/if}
