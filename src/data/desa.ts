export interface PotensiItem {
	slug: string;
	judul: string;
	kategori: 'Wisata' | 'UMKM' | 'Pertanian' | 'Budaya';
	ringkasan: string;
	deskripsi: string[];
	lokasi: string;
	kontak: string;
	unggulan?: boolean;
	gambar: string;
	alt: string;
	kreditNama: string;
	kreditUrl: string;
}

export interface GaleriItem {
	id: string;
	judul: string;
	kategori: 'Alam' | 'UMKM' | 'Budaya' | 'Kegiatan';
	tanggal: string;
	keterangan: string;
	gambar: string;
	alt: string;
	kreditNama: string;
	kreditUrl: string;
}

export interface KutipanItem {
	teks: string;
	penulis: string;
	peran: string;
}

export const desaInfo = {
	nama: 'Padukuhan Kudu',
	tagline: 'GUYUB RUKUN',
	deskripsi:
		'Desa agraris dan ekowisata di kaki perbukitan yang memadukan pertanian organik, kerajinan batik tulis, serta tradisi warga.',
	alamat: 'Jl. Raya Kudu No. 1, Kec. Kudu',
	email: 'pemdes@ngastirejo.desa.id',
	telepon: '(0274) 555-0192',
	jamLayanan: 'Senin sampai Jumat, 08.00–15.00 WIB',
	heroGambar:
		'https://upload.wikimedia.org/wikipedia/commons/thumb/d/d0/PalouseFromSteptoeButteMay2023-2.jpg/1280px-PalouseFromSteptoeButteMay2023-2.jpg',
	heroAlt: 'Perbukitan hijau dan lahan pertanian Padukuhan Kudu di cahaya pagi',
	heroKreditNama: 'Caleb Riston (CC BY 4.0)',
	heroKreditUrl: 'https://commons.wikimedia.org/wiki/File:PalouseFromSteptoeButteMay2023-2.jpg',
	stats: [
		{ label: 'Jumlah penduduk', nilai: '3.420', target: 3420, ket: 'Jiwa tercatat' },
		{ label: 'Kepala keluarga', nilai: '1.085', target: 1085, ket: 'Keluarga aktif' },
		{ label: 'Luas wilayah', nilai: '642', target: 642, ket: 'Hektare lahan' },
		{ label: 'Unit usaha warga', nilai: '48', target: 48, ket: 'UMKM binaan' },
	],
	sejarah:
		'Padukuhan Kudu tumbuh dari permukiman agraris di kaki perbukitan yang subur. Seiring waktu, warga mengembangkan sektor pertanian terpadu, kerajinan rakyat, serta ekowisata berbasis komunitas untuk memperkuat ekonomi desa secara berkelanjutan.',
	visi: 'Terwujudnya Padukuhan Kudu yang mandiri, sejahtera, lestari, dan berbudaya melalui pemberdayaan potensi lokal.',
	misi: [
		'Meningkatkan kualitas pelayanan publik desa yang transparan dan cepat.',
		'Mengembangkan potensi pertanian berkelanjutan dan ketahanan pangan.',
		'Mendorong pertumbuhan UMKM serta pemasaran produk unggulan desa.',
		'Melestarikan seni budaya lokal dan destinasi wisata alam desa.',
	],
	kutipan: [
		{
			teks: 'Setiap helai kain batik kami celupkan dengan warna daun jati dan akar mengkudu dari kebun sendiri, bukan pewarna pabrik.',
			penulis: 'Ibu Ratna',
			peran: 'Perajin Sentra Batik Tulis Kudu',
		},
		{
			teks: 'Air embung yang dulu hanya mengairi sawah saat kemarau, kini menghidupkan warung warga dan ruang belajar alam anak-anak.',
			penulis: 'H. Sutrisno',
			peran: 'Kepala Padukuhan Kudu',
		},
	] as KutipanItem[],
	timeline: [
		{
			tahun: '1985',
			judul: 'Penataan irigasi dan kelompok tani',
			deskripsi:
				'Pembangunan saluran irigasi teknis pertama yang memperluas panen padi warga menjadi dua kali setahun.',
		},
		{
			tahun: '2012',
			judul: 'Pembentukan sentra batik dan UMKM',
			deskripsi:
				'Inisiatif ibu-ibu PKK dan pemuda desa melahirkan sentra batik tulis pewarna alam serta olahan kopi lereng.',
		},
		{
			tahun: '2019',
			judul: 'Revitalisasi Embung Sumber Asri',
			deskripsi:
				'Embung desa ditata menjadi kawasan ekowisata keluarga yang dikelola Pokdarwis dan BUMDes.',
		},
		{
			tahun: '2024',
			judul: 'Portal informasi dan promosi potensi',
			deskripsi:
				'Peluncuran katalog digital desa untuk memperluas jangkauan wisata, produk UMKM, dan transparansi layanan.',
		},
	],
	perangkat: [
		{ nama: 'H. Sutrisno', jabatan: 'Kepala Padukuhan' },
		{ nama: 'Budi Santoso', jabatan: 'Sekretaris Padukuhan' },
		{ nama: 'Siti Aminah', jabatan: 'Kaur Keuangan' },
		{ nama: 'Ahmad Fauzi', jabatan: 'Kasi Kesejahteraan' },
		{ nama: 'Rina Wati', jabatan: 'Kasi Pelayanan' },
	],
	/** Copy for each public page header. Kept here so text is not scattered in markup. */
	halaman: {
		beranda: {
			judul: 'Layanan warga Padukuhan Kudu.',
			ringkas:
				'Ajukan surat pengantar RT/RW secara daring, pantau agenda kegiatan warga, dan kenali potensi padukuhan — tanpa perlu datang ke balai untuk mengurus berkas.',
			layananJudul: 'Layanan warga',
			potensiJudul: 'Potensi pilihan warga',
			potensiRingkas:
				'Pilih kategori di bawah untuk menyaring wisata, kerajinan, pertanian, dan agenda budaya.',
		},
		surat: {
			judul: 'Surat pengantar RT/RW',
			ringkas:
				'Isi formulir di bawah untuk mengajukan surat pengantar. Pengurus RT/RW akan memverifikasi dan menyiapkan surat yang sudah ditandatangani.',
		},
		agenda: {
			judul: 'Agenda padukuhan',
			ringkas: 'Jadwal kegiatan warga, kerja bakti, posyandu, dan pertemuan padukuhan.',
		},
		potensi: {
			judul: 'Potensi',
			ringkas:
				'Ragam potensi unggulan masyarakat dari sektor wisata, UMKM, pertanian, hingga budaya lokal.',
		},
		galeri: {
			judul: 'Galeri potensi dan kegiatan',
			ringkas:
				'Dokumentasi visual keindahan alam, produk unggulan, serta aktivitas sosial budaya masyarakat.',
		},
		profil: {
			judul: 'Profil',
			sejarahJudul: 'Sejarah dan gambaran umum',
			kantorJudul: 'Kantor Balai Padukuhan',
			timelineJudul: 'Jejak perkembangan desa',
		},
	},
	layananFaq: [
		{
			tanya: 'Bagaimana cara mengurus surat pengantar atau domisili?',
			jawab:
				'Ajukan lewat halaman Surat di situs ini, lalu ambil surat yang sudah ditandatangani di Balai Padukuhan pada jam layanan. Bila datang langsung, bawa KTP asli dan Kartu Keluarga.',
		},
		{
			tanya: 'Apakah rombongan wisata perlu reservasi ke Embung atau Sentra Batik?',
			jawab:
				'Untuk kunjungan rombongan atau paket edukasi membatik di atas 15 orang, disarankan menghubungi narahubung Pokdarwis minimal dua hari sebelumnya.',
		},
		{
			tanya: 'Bagaimana pelaku UMKM warga mendaftarkan produk ke katalog desa?',
			jawab:
				'Pelaku usaha dapat menyerahkan profil singkat usaha, foto produk, dan nomor kontak aktif ke Kasi Kesejahteraan di Balai Padukuhan.',
		},
	],
};

export const potensiList: PotensiItem[] = [
	{
		slug: 'embung-sumber-asri',
		judul: 'Embung Sumber Asri',
		kategori: 'Wisata',
		unggulan: true,
		ringkasan:
			'Destinasi wisata air dan ruang terbuka hijau dengan panorama perbukitan serta area kuliner warga.',
		deskripsi: [
			'Embung Sumber Asri awalnya dibangun sebagai tampungan air irigasi pertanian, kini berkembang menjadi destinasi wisata keluarga unggulan di Padukuhan Kudu.',
			'Pengunjung dapat menikmati jalur pejalan kaki tepi air, perahu wisata, gazebo santai, serta jajanan tradisional yang dikelola langsung oleh kelompok sadar wisata (Pokdarwis).',
		],
		lokasi: 'Dusun Krajan, Padukuhan Kudu',
		kontak: 'Pokdarwis Sumber Asri (0812-3456-7890)',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/3/3e/Herbert_Lake_beim_Icefields_Parkway.jpg/1280px-Herbert_Lake_beim_Icefields_Parkway.jpg',
		alt: 'Permukaan air embung tenang memantulkan perbukitan dan kabut pagi',
		kreditNama: 'Florian Fuchs (CC BY 3.0)',
		kreditUrl: 'https://commons.wikimedia.org/wiki/File:Herbert_Lake_beim_Icefields_Parkway.jpg',
	},
	{
		slug: 'sentra-batik-tulis-ngastirejo',
		judul: 'Sentra Batik Tulis Kudu',
		kategori: 'UMKM',
		unggulan: true,
		ringkasan:
			'Kerajinan tenun dan batik tulis motif flora lokal dengan pewarnaan alami ramah lingkungan.',
		deskripsi: [
			'Dikerjakan oleh perajin ibu-ibu PKK dan generasi muda desa, Batik Tulis Kudu mengangkat motif daun jati, padi, dan aliran sungai.',
			'Selain penjualan kain siap pakai, sentra ini membuka paket edukasi membatik bagi pelajar maupun wisatawan.',
		],
		lokasi: 'Dusun Melati RT 03/RW 02',
		kontak: 'Ibu Ratna (0813-9876-5432)',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/4/4b/Hands_and_threads.jpg/1280px-Hands_and_threads.jpg',
		alt: 'Tangan perajin merangkai benang tenun dan pewarnaan kain secara tradisional',
		kreditNama: 'Alberto Buscató Vázquez (CC BY-SA 4.0)',
		kreditUrl: 'https://commons.wikimedia.org/wiki/File:Hands_and_threads.jpg',
	},
	{
		slug: 'kelompok-tani-beras-organik',
		judul: 'Pertanian Beras Organik',
		kategori: 'Pertanian',
		unggulan: true,
		ringkasan:
			'Budidaya padi varietas lokal tanpa pestisida kimia dengan sistem irigasi teknis desa.',
		deskripsi: [
			'Lahan persawahan seluas lebih dari 120 hektare dikelola oleh gabungan kelompok tani (Gapoktan) dengan pupuk kompos mandiri.',
			'Hasil panen dikemas secara higienis oleh BUMDes untuk dipasarkan ke tingkat regional.',
		],
		lokasi: 'Hamparan Sawah Barat, Padukuhan Kudu',
		kontak: 'Gapoktan Makmur (0857-1122-3344)',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/4/4a/Children_playing_in_the_rice_mill_%28edited%29.jpg/1280px-Children_playing_in_the_rice_mill_%28edited%29.jpg',
		alt: 'Hamparan gabah dan aktivitas pascapanen di penggilingan padi warga',
		kreditNama: 'Azimronnie (CC BY-SA 4.0)',
		kreditUrl:
			'https://commons.wikimedia.org/wiki/File:Children_playing_in_the_rice_mill_(edited).jpg',
	},
	{
		slug: 'olahan-kopi-robusta-lereng',
		judul: 'Kopi Robusta Lereng',
		kategori: 'UMKM',
		unggulan: false,
		ringkasan:
			'Biji kopi robusta petik merah hasil kebun warga yang diolah dengan sangrai tradisional.',
		deskripsi: [
			'Kopi ditanam di lahan perbukitan pada ketinggian 600 mdpl oleh petani kebun rakyat.',
			'Tersedia dalam kemasan bubuk maupun biji sangrai dengan karakter rasa cokelat dan karamel yang kuat.',
		],
		lokasi: 'Dusun Puncak, Padukuhan Kudu',
		kontak: 'UMKM Kopi Lereng (0821-4455-6677)',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/3/3b/Cooling_time_for_coffee.jpg/1280px-Cooling_time_for_coffee.jpg',
		alt: 'Biji kopi sangrai yang baru keluar dari mesin pendingin',
		kreditNama: 'Jameswasswa (CC BY-SA 4.0)',
		kreditUrl: 'https://commons.wikimedia.org/wiki/File:Cooling_time_for_coffee.jpg',
	},
	{
		slug: 'kirab-budaya-bersih-desa',
		judul: 'Kirab Budaya Bersih Desa',
		kategori: 'Budaya',
		unggulan: false,
		ringkasan:
			'Tradisi tahunan ungkapan syukur hasil bumi dengan arak-arakan gunungan dan kesenian karawitan.',
		deskripsi: [
			'Diselenggarakan setiap bulan Suro sebagai wujud rasa syukur masyarakat atas kesuburan tanah dan kerukunan warga.',
			'Acara diisi dengan kirab gunungan hasil tani, pentas karawitan, serta wayang kulit semalam suntuk.',
		],
		lokasi: 'Lapangan Balai Padukuhan Kudu',
		kontak: 'Karang Taruna Kudu (0819-2233-4455)',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/4/49/20171115_Noodle_Village_Phonsavan_2599_DxO.jpg/1280px-20171115_Noodle_Village_Phonsavan_2599_DxO.jpg',
		alt: 'Hasil olahan pangan warga dijemur berjajar di rak bambu saat persiapan tradisi desa',
		kreditNama: 'Jakub Hałun (CC BY-SA 4.0)',
		kreditUrl:
			'https://commons.wikimedia.org/wiki/File:20171115_Noodle_Village_Phonsavan_2599_DxO.jpg',
	},
	{
		slug: 'agrowisata-kebun-alpukat',
		judul: 'Agrowisata Kebun Buah',
		kategori: 'Wisata',
		unggulan: false,
		ringkasan:
			'Kebun buah terpadu dengan pengalaman petik buah langsung dan pembibitan unggulan.',
		deskripsi: [
			'Menawarkan wisata edukasi pertanian buah tropis seperti alpukat aligator dan miki.',
			'Pengunjung dapat belajar teknik sambung pucuk sekaligus membeli bibit bersertifikat.',
		],
		lokasi: 'Dusun Timur, Padukuhan Kudu',
		kontak: 'Kelompok Tani Buah (0856-7788-9900)',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/3/3d/Apple_picker_Grythengen_Toten_Norway.jpg/1280px-Apple_picker_Grythengen_Toten_Norway.jpg',
		alt: 'Petani memetik buah segar langsung dari pohon di kebun warga',
		kreditNama: 'Øyvind Holmstad (CC BY-SA 4.0)',
		kreditUrl:
			'https://commons.wikimedia.org/wiki/File:Apple_picker_Grythengen_Toten_Norway.jpg',
	},
];

export const galeriList: GaleriItem[] = [
	{
		id: 'galeri-1',
		judul: 'Pagi di Embung Sumber Asri',
		kategori: 'Alam',
		tanggal: '12 Januari 2025',
		keterangan:
			'Suasana pagi hari di tepi embung dengan pantulan perbukitan dan kabut tipis.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/5/53/Lake_Kinney_mit_Mount_Whitehorn.jpg/1280px-Lake_Kinney_mit_Mount_Whitehorn.jpg',
		alt: 'Danau tenang memantulkan lereng hijau perbukitan',
		kreditNama: 'Florian Fuchs (CC BY 3.0)',
		kreditUrl: 'https://commons.wikimedia.org/wiki/File:Lake_Kinney_mit_Mount_Whitehorn.jpg',
	},
	{
		id: 'galeri-2',
		judul: 'Kerajinan Tenun dan Benang Alam',
		kategori: 'UMKM',
		tanggal: '24 Januari 2025',
		keterangan:
			'Perajin lokal menyiapkan benang dan alat tenun tradisional untuk produksi kain.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/2/25/Nabburg_Freilandmuseum_Kolbeckhof_Webstuhl-20190823-RM-115330.jpg/1280px-Nabburg_Freilandmuseum_Kolbeckhof_Webstuhl-20190823-RM-115330.jpg',
		alt: 'Gulungan benang linen pada alat tenun kayu tradisional',
		kreditNama: 'Ermell (CC BY-SA 4.0)',
		kreditUrl:
			'https://commons.wikimedia.org/wiki/File:Nabburg_Freilandmuseum_Kolbeckhof_Webstuhl-20190823-RM-115330.jpg',
	},
	{
		id: 'galeri-3',
		judul: 'Panen Raya Padi Organik',
		kategori: 'Kegiatan',
		tanggal: '08 Februari 2025',
		keterangan:
			'Pengolahan gabah hasil panen raya musim tanam pertama oleh petani Dusun Krajan.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/4/4a/Children_playing_in_the_rice_mill_%28edited%29.jpg/1280px-Children_playing_in_the_rice_mill_%28edited%29.jpg',
		alt: 'Tumpukan gabah hasil panen di lantai jemur desa',
		kreditNama: 'Azimronnie (CC BY-SA 4.0)',
		kreditUrl:
			'https://commons.wikimedia.org/wiki/File:Children_playing_in_the_rice_mill_(edited).jpg',
	},
	{
		id: 'galeri-4',
		judul: 'Penjemuran Olahan Pangan Warga',
		kategori: 'Budaya',
		tanggal: '19 Februari 2025',
		keterangan:
			'Persiapan bahan pangan tradisional warga menjelang kenduri dan kirab hasil bumi.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/4/49/20171115_Noodle_Village_Phonsavan_2599_DxO.jpg/1280px-20171115_Noodle_Village_Phonsavan_2599_DxO.jpg',
		alt: 'Rak bambu berisi olahan pangan warga yang dijemur di halaman',
		kreditNama: 'Jakub Hałun (CC BY-SA 4.0)',
		kreditUrl:
			'https://commons.wikimedia.org/wiki/File:20171115_Noodle_Village_Phonsavan_2599_DxO.jpg',
	},
	{
		id: 'galeri-5',
		judul: 'Hamparan Lahan Perbukitan',
		kategori: 'Alam',
		tanggal: '03 Maret 2025',
		keterangan:
			'Pemandangan hijau lahan pertanian desa menjelang masa pengisian bulir padi.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/d/d0/PalouseFromSteptoeButteMay2023-2.jpg/1280px-PalouseFromSteptoeButteMay2023-2.jpg',
		alt: 'Lahan perbukitan hijau dilihat dari titik tinggi pada pagi hari',
		kreditNama: 'Caleb Riston (CC BY 4.0)',
		kreditUrl: 'https://commons.wikimedia.org/wiki/File:PalouseFromSteptoeButteMay2023-2.jpg',
	},
	{
		id: 'galeri-6',
		judul: 'Penyangraian Biji Kopi Robusta',
		kategori: 'UMKM',
		tanggal: '15 Maret 2025',
		keterangan:
			'Pengolahan biji kopi petik merah di rumah produksi UMKM Dusun Puncak.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/3/38/Roasted_coffee_beans_on_the_surface._01.jpg/1280px-Roasted_coffee_beans_on_the_surface._01.jpg',
		alt: 'Biji kopi robusta sangrai pilihan dengan tekstur mengilap',
		kreditNama: 'A S M Jobaer (CC BY-SA 4.0)',
		kreditUrl:
			'https://commons.wikimedia.org/wiki/File:Roasted_coffee_beans_on_the_surface._01.jpg',
	},
	{
		id: 'galeri-7',
		judul: 'Sortasi Biji Kopi Hijau',
		kategori: 'UMKM',
		tanggal: '22 Maret 2025',
		keterangan:
			'Pemilahan biji kopi mentah sebelum masuk tahap sangrai oleh kelompok tani kebun.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/c/c5/Green_Bean_Coffee.jpg/1280px-Green_Bean_Coffee.jpg',
		alt: 'Karung goni berisi biji kopi hijau di atas meja kayu',
		kreditNama: 'DeaPeaJay (CC BY-SA 2.0)',
		kreditUrl: 'https://commons.wikimedia.org/wiki/File:Green_Bean_Coffee.jpg',
	},
	{
		id: 'galeri-8',
		judul: 'Panen Buah Kebun Timur',
		kategori: 'Kegiatan',
		tanggal: '05 April 2025',
		keterangan:
			'Warga memetik buah segar dari kebun pembibitan di Dusun Timur.',
		gambar:
			'https://upload.wikimedia.org/wikipedia/commons/thumb/8/86/Apple-tree_blossoms_2017_G3.jpg/1280px-Apple-tree_blossoms_2017_G3.jpg',
		alt: 'Bunga pohon buah bermekaran di kebun warga saat musim panen',
		kreditNama: 'George Chernilevsky (Public domain)',
		kreditUrl: 'https://commons.wikimedia.org/wiki/File:Apple-tree_blossoms_2017_G3.jpg',
	},
];

export const semuaKreditFoto = Array.from(
	new Map(
		[
			{ nama: desaInfo.heroKreditNama, url: desaInfo.heroKreditUrl },
			...potensiList.map((p) => ({ nama: p.kreditNama, url: p.kreditUrl })),
			...galeriList.map((g) => ({ nama: g.kreditNama, url: g.kreditUrl })),
		].map((item) => [item.url, item])
	).values()
);
