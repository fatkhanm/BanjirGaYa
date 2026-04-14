package nlp

// KnownArea is one administrative area entry used by the rule-based extractor.
// The Aliases slice contains lowercase alternative spellings / common misspellings.
// GeoQuery is a ready-made Nominatim query string.
//
// To extend coverage: add rows here.
// To integrate ML: keep this as a reference dataset for training labels.
type KnownArea struct {
	Name      string   // canonical name (mixed-case for display)
	City      string   // broad city: "Jakarta" | "Bogor" | "Depok" | "Tangerang" | "Bekasi"
	SubCity   string   // kota/kab subdivision, e.g. "Jakarta Selatan", "Tangerang Selatan"
	Kecamatan string   // kecamatan (empty when this row IS the kecamatan)
	Kelurahan string   // kelurahan (empty when this row IS the kelurahan)
	GeoQuery  string   // Nominatim search string
	Aliases   []string // all lowercase; include abbreviations / typos
}

// AllAreas returns the master Jabodetabek location list.
func AllAreas() []KnownArea {
	return jabodetabekAreas
}

// jabodetabekAreas is populated by init() below.
// Ordering: most-specific first (kelurahan → kecamatan → city).
var jabodetabekAreas []KnownArea

func init() { jabodetabekAreas = buildAreas() }

// ---------------------------------------------------------------------------
// Builder
// ---------------------------------------------------------------------------

func kec(name, subCity, city, geoSuffix string, aliases ...string) KnownArea {
	return KnownArea{
		Name:      name,
		City:      city,
		SubCity:   subCity,
		Kecamatan: name,
		GeoQuery:  "Kecamatan " + name + ", " + geoSuffix + ", Indonesia",
		Aliases:   aliases,
	}
}

func kel(name, kecamatan, subCity, city, geoSuffix string, aliases ...string) KnownArea {
	return KnownArea{
		Name:      name,
		City:      city,
		SubCity:   subCity,
		Kecamatan: kecamatan,
		Kelurahan: name,
		GeoQuery:  "Kelurahan " + name + ", " + kecamatan + ", " + geoSuffix + ", Indonesia",
		Aliases:   aliases,
	}
}

func buildAreas() []KnownArea {
	areas := []KnownArea{}

	// -------------------------------------------------------------------------
	// JAKARTA — kelurahan (flood-notable, listed most-specific first)
	// -------------------------------------------------------------------------

	// Jakarta Utara — most flood-prone
	areas = append(areas,
		kel("Penjaringan", "Penjaringan", "Jakarta Utara", "Jakarta", "Jakarta Utara", "penjaringan"),
		kel("Pluit", "Penjaringan", "Jakarta Utara", "Jakarta", "Jakarta Utara", "pluit"),
		kel("Kapuk Muara", "Penjaringan", "Jakarta Utara", "Jakarta", "Jakarta Utara", "kapuk muara"),
		kel("Muara Baru", "Penjaringan", "Jakarta Utara", "Jakarta", "Jakarta Utara", "muara baru"),
		kel("Pejagalan", "Penjaringan", "Jakarta Utara", "Jakarta", "Jakarta Utara", "pejagalan"),
		kel("Kapuk", "Cengkareng", "Jakarta Barat", "Jakarta", "Jakarta Barat", "kapuk"),
		kel("Rawa Buaya", "Cengkareng", "Jakarta Barat", "Jakarta", "Jakarta Barat", "rawa buaya"),
		kel("Duri Kosambi", "Cengkareng", "Jakarta Barat", "Jakarta", "Jakarta Barat", "duri kosambi"),
		kel("Angke", "Tambora", "Jakarta Barat", "Jakarta", "Jakarta Barat", "angke"),
		kel("Kalibaru", "Cilincing", "Jakarta Utara", "Jakarta", "Jakarta Utara", "kalibaru"),
		kel("Marunda", "Cilincing", "Jakarta Utara", "Jakarta", "Jakarta Utara", "marunda"),
		kel("Semper Barat", "Cilincing", "Jakarta Utara", "Jakarta", "Jakarta Utara", "semper barat"),
		kel("Semper Timur", "Cilincing", "Jakarta Utara", "Jakarta", "Jakarta Utara", "semper timur"),
		kel("Lagoa", "Koja", "Jakarta Utara", "Jakarta", "Jakarta Utara", "lagoa"),
		kel("Tugu Utara", "Koja", "Jakarta Utara", "Jakarta", "Jakarta Utara", "tugu utara"),
		kel("Tugu Selatan", "Koja", "Jakarta Utara", "Jakarta", "Jakarta Utara", "tugu selatan"),

		// Jakarta Timur — flood-prone
		kel("Kampung Melayu", "Jatinegara", "Jakarta Timur", "Jakarta", "Jakarta Timur", "kampung melayu"),
		kel("Bidara Cina", "Jatinegara", "Jakarta Timur", "Jakarta", "Jakarta Timur", "bidara cina"),
		kel("Cipinang Besar Selatan", "Jatinegara", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cipinang besar selatan", "cipinang besar"),
		kel("Cipinang Besar Utara", "Jatinegara", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cipinang besar utara"),
		kel("Cipinang Muara", "Jatinegara", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cipinang muara"),
		kel("Cipinang Cempedak", "Jatinegara", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cipinang cempedak"),
		kel("Kebon Pala", "Makasar", "Jakarta Timur", "Jakarta", "Jakarta Timur", "kebon pala"),
		kel("Cawang", "Kramat Jati", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cawang"),
		kel("Cililitan", "Kramat Jati", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cililitan"),
		kel("Kramat Jati", "Kramat Jati", "Jakarta Timur", "Jakarta", "Jakarta Timur", "kramat jati"),
		kel("Gedong", "Pasar Rebo", "Jakarta Timur", "Jakarta", "Jakarta Timur", "gedong"),
		kel("Pondok Bambu", "Duren Sawit", "Jakarta Timur", "Jakarta", "Jakarta Timur", "pondok bambu"),
		kel("Klender", "Duren Sawit", "Jakarta Timur", "Jakarta", "Jakarta Timur", "klender"),
		kel("Penggilingan", "Cakung", "Jakarta Timur", "Jakarta", "Jakarta Timur", "penggilingan"),
		kel("Cakung Barat", "Cakung", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cakung barat"),
		kel("Cakung Timur", "Cakung", "Jakarta Timur", "Jakarta", "Jakarta Timur", "cakung timur"),
		kel("Rawa Terate", "Cakung", "Jakarta Timur", "Jakarta", "Jakarta Timur", "rawa terate"),

		// Jakarta Selatan
		kel("Bukit Duri", "Tebet", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "bukit duri"),
		kel("Kebon Baru", "Tebet", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "kebon baru"),
		kel("Manggarai", "Tebet", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "manggarai"),
		kel("Rawajati", "Pancoran", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "rawajati", "rawa jati"),
		kel("Cawang", "Kramat Jati", "Jakarta Timur", "Jakarta", "Jakarta Timur"),
		kel("Pejaten Timur", "Pasar Minggu", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "pejaten timur"),
		kel("Pejaten Barat", "Pasar Minggu", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "pejaten barat"),
		kel("Cilandak Barat", "Cilandak", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "cilandak barat"),

		// Jakarta Barat
		kel("Taman Sari", "Taman Sari", "Jakarta Barat", "Jakarta", "Jakarta Barat", "taman sari"),
		kel("Grogol", "Grogol Petamburan", "Jakarta Barat", "Jakarta", "Jakarta Barat", "grogol"),
		kel("Tomang", "Grogol Petamburan", "Jakarta Barat", "Jakarta", "Jakarta Barat", "tomang"),
		kel("Kedoya Utara", "Kebon Jeruk", "Jakarta Barat", "Jakarta", "Jakarta Barat", "kedoya utara"),
		kel("Kedoya Selatan", "Kebon Jeruk", "Jakarta Barat", "Jakarta", "Jakarta Barat", "kedoya selatan"),
		kel("Kalideres", "Kalideres", "Jakarta Barat", "Jakarta", "Jakarta Barat", "kalideres"),
		kel("Pegadungan", "Kalideres", "Jakarta Barat", "Jakarta", "Jakarta Barat", "pegadungan"),

		// Jakarta Pusat
		kel("Petamburan", "Tanah Abang", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "petamburan"),
		kel("Karet Tengsin", "Tanah Abang", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "karet tengsin"),
		kel("Bendungan Hilir", "Tanah Abang", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "bendungan hilir", "benhil"),
		kel("Kemayoran", "Kemayoran", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "kemayoran"),
	)

	// -------------------------------------------------------------------------
	// JAKARTA — kecamatan
	// -------------------------------------------------------------------------

	// Jakarta Pusat
	areas = append(areas,
		kec("Gambir", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "gambir"),
		kec("Sawah Besar", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "sawah besar"),
		kec("Kemayoran", "Jakarta Pusat", "Jakarta", "Jakarta Pusat"),
		kec("Senen", "Jakarta Pusat", "Jakarta", "Jakarta Pusat"),
		kec("Cempaka Putih", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "cempaka putih"),
		kec("Menteng", "Jakarta Pusat", "Jakarta", "Jakarta Pusat"),
		kec("Tanah Abang", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "tanah abang"),
		kec("Johar Baru", "Jakarta Pusat", "Jakarta", "Jakarta Pusat", "johar baru"),
	)

	// Jakarta Utara
	areas = append(areas,
		kec("Penjaringan", "Jakarta Utara", "Jakarta", "Jakarta Utara"),
		kec("Pademangan", "Jakarta Utara", "Jakarta", "Jakarta Utara"),
		kec("Tanjung Priok", "Jakarta Utara", "Jakarta", "Jakarta Utara", "tanjung priok", "tanjungpriok"),
		kec("Koja", "Jakarta Utara", "Jakarta", "Jakarta Utara"),
		kec("Kelapa Gading", "Jakarta Utara", "Jakarta", "Jakarta Utara", "kelapa gading"),
		kec("Cilincing", "Jakarta Utara", "Jakarta", "Jakarta Utara"),
	)

	// Jakarta Barat
	areas = append(areas,
		kec("Cengkareng", "Jakarta Barat", "Jakarta", "Jakarta Barat"),
		kec("Grogol Petamburan", "Jakarta Barat", "Jakarta", "Jakarta Barat", "grogol petamburan", "grogol"),
		kec("Taman Sari", "Jakarta Barat", "Jakarta", "Jakarta Barat", "taman sari"),
		kec("Tambora", "Jakarta Barat", "Jakarta", "Jakarta Barat"),
		kec("Kebon Jeruk", "Jakarta Barat", "Jakarta", "Jakarta Barat", "kebon jeruk"),
		kec("Kembangan", "Jakarta Barat", "Jakarta", "Jakarta Barat"),
		kec("Kalideres", "Jakarta Barat", "Jakarta", "Jakarta Barat"),
		kec("Pal Merah", "Jakarta Barat", "Jakarta", "Jakarta Barat", "pal merah", "palmerah"),
	)

	// Jakarta Selatan
	areas = append(areas,
		kec("Tebet", "Jakarta Selatan", "Jakarta", "Jakarta Selatan"),
		kec("Setiabudi", "Jakarta Selatan", "Jakarta", "Jakarta Selatan"),
		kec("Mampang Prapatan", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "mampang prapatan", "mampang"),
		kec("Pasar Minggu", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "pasar minggu"),
		kec("Cilandak", "Jakarta Selatan", "Jakarta", "Jakarta Selatan"),
		kec("Kebayoran Baru", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "kebayoran baru"),
		kec("Kebayoran Lama", "Jakarta Selatan", "Jakarta", "Jakarta Selatan", "kebayoran lama"),
		kec("Pesanggrahan", "Jakarta Selatan", "Jakarta", "Jakarta Selatan"),
		kec("Jagakarsa", "Jakarta Selatan", "Jakarta", "Jakarta Selatan"),
		kec("Pancoran", "Jakarta Selatan", "Jakarta", "Jakarta Selatan"),
	)

	// Jakarta Timur
	areas = append(areas,
		kec("Matraman", "Jakarta Timur", "Jakarta", "Jakarta Timur"),
		kec("Jatinegara", "Jakarta Timur", "Jakarta", "Jakarta Timur"),
		kec("Duren Sawit", "Jakarta Timur", "Jakarta", "Jakarta Timur", "duren sawit"),
		kec("Kramat Jati", "Jakarta Timur", "Jakarta", "Jakarta Timur", "kramat jati"),
		kec("Pasar Rebo", "Jakarta Timur", "Jakarta", "Jakarta Timur", "pasar rebo"),
		kec("Ciracas", "Jakarta Timur", "Jakarta", "Jakarta Timur"),
		kec("Cipayung", "Jakarta Timur", "Jakarta", "Jakarta Timur"),
		kec("Makasar", "Jakarta Timur", "Jakarta", "Jakarta Timur"),
		kec("Cakung", "Jakarta Timur", "Jakarta", "Jakarta Timur"),
		kec("Pulo Gadung", "Jakarta Timur", "Jakarta", "Jakarta Timur", "pulo gadung", "pulogadung"),
	)

	// -------------------------------------------------------------------------
	// BOGOR — kota
	// -------------------------------------------------------------------------
	areas = append(areas,
		kec("Bogor Utara", "Bogor Kota", "Bogor", "Bogor, Jawa Barat", "bogor utara"),
		kec("Bogor Selatan", "Bogor Kota", "Bogor", "Bogor, Jawa Barat", "bogor selatan"),
		kec("Bogor Timur", "Bogor Kota", "Bogor", "Bogor, Jawa Barat", "bogor timur"),
		kec("Bogor Barat", "Bogor Kota", "Bogor", "Bogor, Jawa Barat", "bogor barat"),
		kec("Bogor Tengah", "Bogor Kota", "Bogor", "Bogor, Jawa Barat", "bogor tengah"),
		kec("Tanah Sareal", "Bogor Kota", "Bogor", "Bogor, Jawa Barat", "tanah sareal"),
	)

	// Notable Bogor Kabupaten (flood-prone)
	areas = append(areas,
		kec("Cibinong", "Bogor Kabupaten", "Bogor", "Cibinong, Bogor, Jawa Barat"),
		kec("Cileungsi", "Bogor Kabupaten", "Bogor", "Cileungsi, Bogor, Jawa Barat"),
		kec("Gunung Putri", "Bogor Kabupaten", "Bogor", "Gunung Putri, Bogor, Jawa Barat", "gunung putri"),
		kec("Cisarua", "Bogor Kabupaten", "Bogor", "Cisarua, Bogor, Jawa Barat"),
		kec("Jonggol", "Bogor Kabupaten", "Bogor", "Jonggol, Bogor, Jawa Barat"),
	)

	// -------------------------------------------------------------------------
	// DEPOK
	// -------------------------------------------------------------------------
	areas = append(areas,
		kec("Beji", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Cimanggis", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Limo", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Pancoran Mas", "Depok Kota", "Depok", "Depok, Jawa Barat", "pancoran mas"),
		kec("Sukmajaya", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Sawangan", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Bojongsari", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Cipayung", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Cilodong", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Tapos", "Depok Kota", "Depok", "Depok, Jawa Barat"),
		kec("Cinere", "Depok Kota", "Depok", "Depok, Jawa Barat"),
	)

	// -------------------------------------------------------------------------
	// TANGERANG — kota
	// -------------------------------------------------------------------------
	areas = append(areas,
		kec("Tangerang", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Ciledug", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Larangan", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Karang Tengah", "Tangerang Kota", "Tangerang", "Tangerang, Banten", "karang tengah"),
		kec("Cipondoh", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Pinang", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Cibodas", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Periuk", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Batuceper", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Neglasari", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Benda", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Jatiuwung", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
		kec("Karawaci", "Tangerang Kota", "Tangerang", "Tangerang, Banten"),
	)

	// Tangerang Selatan
	areas = append(areas,
		kec("Ciputat", "Tangerang Selatan", "Tangerang", "Tangerang Selatan, Banten"),
		kec("Ciputat Timur", "Tangerang Selatan", "Tangerang", "Tangerang Selatan, Banten", "ciputat timur"),
		kec("Pamulang", "Tangerang Selatan", "Tangerang", "Tangerang Selatan, Banten"),
		kec("Pondok Aren", "Tangerang Selatan", "Tangerang", "Tangerang Selatan, Banten", "pondok aren"),
		kec("Serpong", "Tangerang Selatan", "Tangerang", "Tangerang Selatan, Banten"),
		kec("Serpong Utara", "Tangerang Selatan", "Tangerang", "Tangerang Selatan, Banten", "serpong utara"),
		kec("Setu", "Tangerang Selatan", "Tangerang", "Tangerang Selatan, Banten"),
	)

	// Notable Tangerang Kabupaten
	areas = append(areas,
		kec("Balaraja", "Tangerang Kabupaten", "Tangerang", "Balaraja, Tangerang, Banten"),
		kec("Tigaraksa", "Tangerang Kabupaten", "Tangerang", "Tigaraksa, Tangerang, Banten"),
		kec("Legok", "Tangerang Kabupaten", "Tangerang", "Legok, Tangerang, Banten"),
	)

	// -------------------------------------------------------------------------
	// BEKASI — kota
	// -------------------------------------------------------------------------
	areas = append(areas,
		kec("Bekasi Barat", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "bekasi barat"),
		kec("Bekasi Timur", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "bekasi timur"),
		kec("Bekasi Selatan", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "bekasi selatan"),
		kec("Bekasi Utara", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "bekasi utara"),
		kec("Jatiasih", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat"),
		kec("Bantar Gebang", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "bantar gebang", "bantargebang"),
		kec("Mustikajaya", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat"),
		kec("Rawalumbu", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat"),
		kec("Medansatria", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "medan satria"),
		kec("Pondok Gede", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "pondok gede"),
		kec("Pondok Melati", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat", "pondok melati"),
		kec("Jatisampurna", "Bekasi Kota", "Bekasi", "Bekasi, Jawa Barat"),
	)

	// Notable Bekasi Kabupaten
	areas = append(areas,
		kec("Cikarang Barat", "Bekasi Kabupaten", "Bekasi", "Cikarang, Bekasi, Jawa Barat", "cikarang barat"),
		kec("Cikarang Timur", "Bekasi Kabupaten", "Bekasi", "Cikarang, Bekasi, Jawa Barat", "cikarang timur"),
		kec("Tambun Selatan", "Bekasi Kabupaten", "Bekasi", "Tambun, Bekasi, Jawa Barat", "tambun selatan"),
		kec("Tambun Utara", "Bekasi Kabupaten", "Bekasi", "Tambun, Bekasi, Jawa Barat", "tambun utara"),
		kec("Cibitung", "Bekasi Kabupaten", "Bekasi", "Cibitung, Bekasi, Jawa Barat"),
		kec("Cabangbungin", "Bekasi Kabupaten", "Bekasi", "Cabangbungin, Bekasi, Jawa Barat"),
	)

	return areas
}

// FloodKeywords are Indonesian terms strongly associated with flood events.
// Used to score context relevance when a location name appears in text.
var FloodKeywords = []string{
	"banjir", "genangan", "terendam", "luapan", "rob", "meluap",
	"air naik", "ketinggian air", "banjir bandang", "banjir kiriman",
	"warga mengungsi", "rumah terendam", "jalan tergenang",
	"tanggul jebol", "drainase", "hujan deras", "curah hujan",
}
