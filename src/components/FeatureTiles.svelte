<script lang="ts">
	// Feature tiles: the village-client pattern (big tap targets, icon + label).
	// Icons from icons8 (color, 96px) so they read at a glance for older users.

	type Tile = {
		href: string;
		label: string;
		hint: string;
		bg: string;
		icon: string;
	};

	const tiles: Tile[] = [
		{
			href: '/layanan/surat-pengantar',
			label: 'Surat pengantar',
			hint: 'Ajukan surat RT/RW',
			bg: 'bg-green-soft',
			fg: 'text-ink',
			icon: 'https://img.icons8.com/color/96/document.png',
		},
		{
			href: '/layanan/surat-pengantar?tab=riwayat',
			label: 'Riwayat surat',
			hint: 'Cek status permohonan',
			bg: 'bg-paper-3',
			icon: 'https://img.icons8.com/color/96/clock.png',
		},
		{
			href: '/agenda',
			label: 'Agenda',
			hint: 'Acara dan kegiatan warga',
			bg: 'bg-marigold/20',
			icon: 'https://img.icons8.com/color/96/calendar--v1.png',
		},
		{
			href: '/potensi',
			label: 'Potensi warga',
			hint: 'Wisata, kerajinan, pertanian',
			bg: 'bg-green-soft',
			icon: 'https://img.icons8.com/color/96/leaf.png',
		},
		{
			href: '/galeri',
			label: 'Galeri',
			hint: 'Foto kegiatan dan desa',
			bg: 'bg-paper-3',
			icon: 'https://img.icons8.com/color/96/image-gallery.png',
		},
		{
			href: '/profil',
			label: 'Profil desa',
			hint: 'Sejarah dan struktur',
			bg: 'bg-marigold/20',
			icon: 'https://img.icons8.com/color/96/shield.png',
		},
	];
</script>

<ul class="grid grid-cols-3 gap-3 sm:grid-cols-6 list-none p-0 m-0">
	{#each tiles as t (t.href)}
		<li>
			<a
				href={t.href}
				class="flex flex-col items-center gap-2 py-2 text-center no-underline group"
			>
				<span
					class={`${t.bg} rounded-[14px] w-full aspect-square flex items-center justify-center border border-rule transition-colors group-hover:border-ink`}
				>
					<img
						src={t.icon}
						alt=""
						width="48"
						height="48"
						loading="lazy"
						decoding="async"
						class="w-10 h-10 sm:w-12 sm:h-12 object-contain"
					/>
				</span>
				<span class="text-xs sm:text-sm font-medium text-ink leading-tight">{t.label}</span>
				<span class="hidden sm:block text-xs text-muted leading-tight">{t.hint}</span>
			</a>
		</li>
	{/each}
</ul>
