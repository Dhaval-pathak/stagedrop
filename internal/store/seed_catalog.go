package store

type seedShowtime struct {
	suffix string
	slot   string
	format string
	hour   int
	min    int
}

type seedRow struct {
	label     string
	count     int
	bestMin   int
	bestMax   int
	accessMin int
	accessMax int
}

type seedTier struct {
	suffix    string
	tier      string
	basePrice float64
	maxPrice  float64
	rows      []seedRow
}

type seedEvent struct {
	id, slug, title, desc, category, city, venue, gradient, imageURL, badge, seatLayout string
	daysOut                                                                             int
	showtimes                                                                           []seedShowtime
	tiers                                                                               []seedTier
}

func buildSeedCatalog() []seedEvent {
	concertShows := []seedShowtime{
		{"st1", "05:30 PM", "SUNSET", 17, 30},
		{"st2", "07:30 PM", "DOLBY 360", 19, 30},
		{"st3", "09:45 PM", "LASER", 21, 45},
	}
	comedyShows := []seedShowtime{
		{"st1", "06:00 PM", "LIVE", 18, 0},
		{"st2", "08:15 PM", "SPECIAL", 20, 15},
		{"st3", "10:15 PM", "LATE SHOW", 22, 15},
	}
	screeningShows := []seedShowtime{
		{"st1", "07:00 PM", "4K LASER", 19, 0},
		{"st2", "08:30 PM", "IMAX", 20, 30},
		{"st3", "10:00 PM", "LOUNGE", 22, 0},
	}
	techShows := []seedShowtime{
		{"st1", "09:30 AM", "KEYNOTE", 9, 30},
		{"st2", "01:30 PM", "SYSTEMS", 13, 30},
		{"st3", "04:30 PM", "AI LABS", 16, 30},
	}
	theatreShows := []seedShowtime{
		{"st1", "04:30 PM", "MATINEE", 16, 30},
		{"st2", "07:30 PM", "PREMIERE", 19, 30},
		{"st3", "09:30 PM", "ENCORE", 21, 30},
	}

	threeTheaterTiers := func(vipBase, vipMax, goldBase, goldMax, genBase, genMax float64) []seedTier {
		return []seedTier{
			{
				suffix: "vip", tier: "VIP", basePrice: vipBase, maxPrice: vipMax,
				rows: []seedRow{
					{label: "J", count: 10, bestMin: 4, bestMax: 7},
					{label: "I", count: 10, bestMin: 4, bestMax: 7},
				},
			},
			{
				suffix: "gold", tier: "GOLD", basePrice: goldBase, maxPrice: goldMax,
				rows: []seedRow{
					{label: "H", count: 14, bestMin: 5, bestMax: 10},
					{label: "G", count: 14, bestMin: 5, bestMax: 10},
					{label: "F", count: 14, bestMin: 5, bestMax: 10},
					{label: "E", count: 14, bestMin: 5, bestMax: 10},
				},
			},
			{
				suffix: "general", tier: "GENERAL", basePrice: genBase, maxPrice: genMax,
				rows: []seedRow{
					{label: "D", count: 14, bestMin: 5, bestMax: 10},
					{label: "C", count: 14, bestMin: 5, bestMax: 10},
					{label: "B", count: 14, bestMin: 5, bestMax: 10},
					{label: "A", count: 14, bestMin: 5, bestMax: 10, accessMin: 1, accessMax: 2},
				},
			},
		}
	}

	twoTheaterTiers := func(vipBase, vipMax, genBase, genMax float64) []seedTier {
		return []seedTier{
			{
				suffix: "vip", tier: "VIP", basePrice: vipBase, maxPrice: vipMax,
				rows: []seedRow{
					{label: "H", count: 10, bestMin: 4, bestMax: 7},
					{label: "G", count: 10, bestMin: 4, bestMax: 7},
				},
			},
			{
				suffix: "general", tier: "GENERAL", basePrice: genBase, maxPrice: genMax,
				rows: []seedRow{
					{label: "F", count: 14, bestMin: 5, bestMax: 10},
					{label: "E", count: 14, bestMin: 5, bestMax: 10},
					{label: "D", count: 14, bestMin: 5, bestMax: 10},
					{label: "C", count: 14, bestMin: 5, bestMax: 10},
					{label: "B", count: 14, bestMin: 5, bestMax: 10},
					{label: "A", count: 14, bestMin: 5, bestMax: 10, accessMin: 1, accessMax: 2},
				},
			},
		}
	}

	// Circular Center-Stage Stadium layout: PIT, VIP Lounges (VL/VR), Center VIP Bowl (VP),
	// Fan Zones (FL/FR), Level 1 Stands (A1..A16), and Level 2 Outer Ring Stands (B1..B24).
	threeStadiumTiers := func(vipBase, vipMax, goldBase, goldMax, genBase, genMax float64) []seedTier {
		return []seedTier{
			{
				suffix: "vip", tier: "VIP", basePrice: vipBase, maxPrice: vipMax,
				rows: []seedRow{
					{label: "PIT", count: 12, bestMin: 1, bestMax: 12},
					{label: "VL", count: 6, bestMin: 2, bestMax: 5},
					{label: "VR", count: 6, bestMin: 2, bestMax: 5},
					{label: "VP", count: 12, bestMin: 3, bestMax: 10},
				},
			},
			{
				suffix: "gold", tier: "GOLD", basePrice: goldBase, maxPrice: goldMax,
				rows: []seedRow{
					{label: "FL", count: 10, bestMin: 3, bestMax: 8, accessMin: 9, accessMax: 10},
					{label: "FR", count: 10, bestMin: 3, bestMax: 8, accessMin: 9, accessMax: 10},
					{label: "A", count: 16, bestMin: 6, bestMax: 11, accessMin: 1, accessMax: 2},
				},
			},
			{
				suffix: "general", tier: "GENERAL", basePrice: genBase, maxPrice: genMax,
				rows: []seedRow{
					{label: "B", count: 24, bestMin: 10, bestMax: 15, accessMin: 1, accessMax: 2},
				},
			},
		}
	}

	gradCoral := "linear-gradient(135deg, #f43f5e 0%, #f97316 100%)"
	gradAmber := "linear-gradient(135deg, #f59e0b 0%, #ef4444 100%)"
	gradSky := "linear-gradient(135deg, #0284c7 0%, #f43f5e 100%)"
	gradSlate := "linear-gradient(135deg, #334155 0%, #e11d48 100%)"

	catalog := []seedEvent{
		{
			id: "evt_diljit_blr", slug: "diljit-dosanjh-dil-luminati-blr", title: "Diljit Dosanjh — Dil-Luminati Arena",
			desc: "Sold-out center-stage stadium production with 360-degree pyrotechnics, kinetic light rigs, and high-energy live hits.",
			category: "Music", city: "Bengaluru", venue: "M. Chinnaswamy Arena", gradient: gradCoral, imageURL: "/assets/events/diljit-luminati.jpg",
			badge: "Flash Drop", seatLayout: "STADIUM_CENTER", daysOut: 7, showtimes: concertShows,
			tiers: threeStadiumTiers(4999, 7999, 2499, 3999, 1199, 1899),
		},
		{
			id: "evt_ar_rahman", slug: "ar-rahman-symphony-delhi", title: "A.R. Rahman — Symphony Live",
			desc: "An unforgettable orchestral bowl evening featuring 60 live musicians, runway stage, and iconic cinematic scores.",
			category: "Music", city: "New Delhi", venue: "JLN Stadium Bowl", gradient: gradAmber, imageURL: "/assets/events/ar-rahman-symphony.jpg",
			badge: "Flagship", seatLayout: "STADIUM_CENTER", daysOut: 12, showtimes: concertShows,
			tiers: threeStadiumTiers(6999, 10999, 3499, 5499, 1499, 2399),
		},
		{
			id: "evt_zakir_khan", slug: "zakir-khan-tathastu-ggn", title: "Zakir Khan — Tathastu Special",
			desc: "Two hours of brand-new storytelling, sharp wit, and crowd favorites in an intimate auditorium.",
			category: "Comedy", city: "Gurugram", venue: "Apparel House Auditorium", gradient: gradSlate, imageURL: "/assets/events/zakir-khan-tathastu.jpg",
			badge: "Limited Seats", seatLayout: "THEATER", daysOut: 5, showtimes: comedyShows,
			tiers: twoTheaterTiers(1999, 3199, 799, 1299),
		},
		{
			id: "evt_sunburn_blr", slug: "sunburn-arena-electronic-blr", title: "Sunburn Arena: Electronic Nights",
			desc: "High-energy bass drops, 360-degree laser tunnels, and late-night festival production under the stars.",
			category: "Festival", city: "Bengaluru", venue: "Bhartiya City Arena", gradient: gradCoral, imageURL: "/assets/events/sunburn-electronic.jpg",
			badge: "Selling Fast", seatLayout: "STADIUM_CENTER", daysOut: 15, showtimes: concertShows,
			tiers: threeStadiumTiers(5499, 8799, 2999, 4799, 1599, 2499),
		},
		{
			id: "evt_f1_screening", slug: "f1-grand-prix-live-blr", title: "F1 Grand Prix Screening & Sim Zone",
			desc: "4K giant screen race screening with live telemetry commentary and racing simulators.",
			category: "Sports", city: "Bengaluru", venue: "Indiranagar Rooftop Dome", gradient: gradSlate, imageURL: "/assets/events/f1-screening.jpg",
			badge: "Watch Party", seatLayout: "THEATER", daysOut: 9, showtimes: screeningShows,
			tiers: twoTheaterTiers(1499, 2399, 599, 999),
		},
		{
			id: "evt_ai_summit", slug: "bengaluru-go-ai-summit", title: "Bengaluru Systems, Go & AI Summit",
			desc: "Deep-dive engineering talks on distributed locks, Go concurrency, and production RAG pipelines.",
			category: "Tech", city: "Bengaluru", venue: "BIEC Convention Hall", gradient: gradSky, imageURL: "/assets/events/go-ai-summit.jpg",
			badge: "Developers", seatLayout: "THEATER", daysOut: 18, showtimes: techShows,
			tiers: twoTheaterTiers(3999, 5999, 1299, 1999),
		},
		{
			id: "evt_prateek_kuhad", slug: "prateek-kuhad-silhouettes", title: "Prateek Kuhad — Silhouettes Tour",
			desc: "Acoustic indie evening under warm string lights with an extended center-ramp encore set.",
			category: "Music", city: "Gurugram", venue: "Leisure Valley Arena", gradient: gradAmber, imageURL: "/assets/events/prateek-kuhad-tour.jpg",
			badge: "Acoustic", seatLayout: "STADIUM_CENTER", daysOut: 21, showtimes: concertShows,
			tiers: threeStadiumTiers(3499, 5499, 1999, 3199, 999, 1599),
		},
		{
			id: "evt_biswa_comedy", slug: "biswa-kalyan-rath-live", title: "Biswa Kalyan Rath — Unfiltered",
			desc: "Sharp observational comedy night recorded live with zero phones allowed in the front rows.",
			category: "Comedy", city: "Bengaluru", venue: "Good Shepherd Auditorium", gradient: gradSky, imageURL: "/assets/events/biswa-unfiltered.jpg",
			badge: "Weekend", seatLayout: "THEATER", daysOut: 4, showtimes: comedyShows,
			tiers: twoTheaterTiers(1499, 2399, 699, 1099),
		},
		{
			id: "evt_cricket_finale", slug: "champions-cricket-fanpark", title: "T20 Finale Bowl & Fan Park",
			desc: "Floodlit stadium viewing bowl, giant 360-degree LED cube, team merch zones, and post-match DJ set.",
			category: "Sports", city: "New Delhi", venue: "Feroz Shah Kotla Bowl", gradient: gradCoral, imageURL: "/assets/events/cricket-fanpark.jpg",
			badge: "Fan Bowl", seatLayout: "STADIUM_CENTER", daysOut: 11, showtimes: screeningShows,
			tiers: threeStadiumTiers(2499, 3999, 1299, 2199, 599, 999),
		},
		{
			id: "evt_nh7_indie", slug: "nh7-indie-weekender-pune", title: "NH7 Indie Weekender Showcase",
			desc: "Multiple circular festival stages of indie rock, hip-hop, and fusion artists across a two-day carnival.",
			category: "Festival", city: "Pune", venue: "Mahalakshmi Festival Bowl", gradient: gradAmber, imageURL: "/assets/events/nh7-weekender.jpg",
			badge: "2-Day Pass", seatLayout: "STADIUM_CENTER", daysOut: 28, showtimes: concertShows,
			tiers: threeStadiumTiers(4499, 6999, 2299, 3599, 999, 1599),
		},
		{
			id: "evt_arijit_hyd", slug: "arijit-singh-live-gachibowli", title: "Arijit Singh — Soul Arena Live",
			desc: "Three hours of timeless melodies, full symphony accompaniment, and a catwalk ramp into the VIP bowl.",
			category: "Music", city: "Hyderabad", venue: "Gachibowli Stadium", gradient: gradCoral, imageURL: "/assets/events/arijit-gachibowli.jpg",
			badge: "Headline", seatLayout: "STADIUM_CENTER", daysOut: 6, showtimes: concertShows,
			tiers: threeStadiumTiers(5999, 9499, 2999, 4699, 1399, 2199),
		},
		{
			id: "evt_anuv_jain_del", slug: "anuv-jain-dastakhat-delhi", title: "Anuv Jain — Dastakhat Tour",
			desc: "Intimate rooftop melodies, stripped-back guitar arrangements, and sunset Delhi skyline views.",
			category: "Music", city: "New Delhi", venue: "Siri Fort Open Amphitheatre", gradient: gradAmber, imageURL: "/assets/events/anuv-jain-delhi.jpg",
			badge: "Trending", seatLayout: "THEATER", daysOut: 8, showtimes: concertShows,
			tiers: twoTheaterTiers(2499, 3899, 999, 1599),
		},
		{
			id: "evt_vir_das_blr", slug: "vir-das-mind-fool-blr", title: "Vir Das — World Comedy Tour",
			desc: "Emmy-winning stand-up hour tackling global culture, startups, and modern Indian life.",
			category: "Comedy", city: "Bengaluru", venue: "Chowdiah Memorial Hall", gradient: gradSlate, imageURL: "/assets/events/vir-das-blr.jpg",
			badge: "Bestseller", seatLayout: "THEATER", daysOut: 10, showtimes: comedyShows,
			tiers: twoTheaterTiers(2999, 4499, 1199, 1899),
		},
		{
			id: "evt_sunwave_goa", slug: "goa-sunwave-beach-festival", title: "Sunwave Goa Beachside Electronic",
			desc: "Twilight progressive house and techno stages set right on Vagator cliffs with ocean views.",
			category: "Festival", city: "Goa", venue: "Vagator Hilltop Arena", gradient: gradCoral, imageURL: "/assets/events/goa-sunwave-fest.jpg",
			badge: "Beach Stage", seatLayout: "STADIUM_CENTER", daysOut: 16, showtimes: concertShows,
			tiers: threeStadiumTiers(4799, 7499, 2499, 3899, 1199, 1899),
		},
		{
			id: "evt_abhishek_upmanyu", slug: "abhishek-upmanyu-toxic-pune", title: "Abhishek Upmanyu — Crowd Work Night",
			desc: "Rapid-fire punchlines and unfiltered audience banter recorded in Pune.",
			category: "Comedy", city: "Pune", venue: "Balgandharva Rang Mandir", gradient: gradAmber, imageURL: "/assets/events/abhishek-upmanyu.jpg",
			badge: "Fast Filling", seatLayout: "THEATER", daysOut: 6, showtimes: comedyShows,
			tiers: twoTheaterTiers(1799, 2799, 699, 1099),
		},
		{
			id: "evt_ipl_derby_blr", slug: "bengaluru-t20-derby-bowl", title: "Bengaluru Super T20 Clash",
			desc: "High-voltage night cricket under floodlights with Level 1 and Level 2 bowl stands.",
			category: "Sports", city: "Bengaluru", venue: "Chinnaswamy Bowl", gradient: gradCoral, imageURL: "/assets/events/bengaluru-derby-bowl.jpg",
			badge: "Matchday", seatLayout: "STADIUM_CENTER", daysOut: 14, showtimes: screeningShows,
			tiers: threeStadiumTiers(5499, 8999, 2799, 4499, 1299, 1999),
		},
		{
			id: "evt_gophercon_blr", slug: "gophercon-india-bengaluru", title: "GopherCon India — Concurrency Track",
			desc: "Two days of Go runtime internals, scheduler deep dives, pgx benchmarks, and production workshops.",
			category: "Tech", city: "Bengaluru", venue: "Sheraton Grand Convention", gradient: gradSky, imageURL: "/assets/events/gophercon-india.jpg",
			badge: "Tech Conf", seatLayout: "THEATER", daysOut: 22, showtimes: techShows,
			tiers: threeTheaterTiers(4999, 7499, 2499, 3799, 1199, 1799),
		},
		{
			id: "evt_ritviz_chd", slug: "ritviz-mimmi-arena-chd", title: "Ritviz — Liggi Bass Arena",
			desc: "Bass-heavy electronic fusion live show with kinetic LED pillars and center stage ramp.",
			category: "Music", city: "Chandigarh", venue: "Sector 34 Exhibition Arena", gradient: gradCoral, imageURL: "/assets/events/ritviz-chandigarh.jpg",
			badge: "Youth Fest", seatLayout: "STADIUM_CENTER", daysOut: 13, showtimes: concertShows,
			tiers: threeStadiumTiers(3499, 5499, 1799, 2899, 799, 1299),
		},
		{
			id: "evt_kenneth_chn", slug: "kenny-sebastian-professor-chn", title: "Kenny Sebastian — Musical Comedy Night",
			desc: "Original comedy songs mixed with classic South Indian family nostalgia.",
			category: "Comedy", city: "Chennai", venue: "Music Academy Auditorium", gradient: gradAmber, imageURL: "/assets/events/kenneth-chennai.jpg",
			badge: "Fan Favorite", seatLayout: "THEATER", daysOut: 9, showtimes: comedyShows,
			tiers: twoTheaterTiers(1699, 2599, 649, 1049),
		},
		{
			id: "evt_jaipur_folk", slug: "jaipur-heritage-folk-fusion", title: "Jaipur Royal Folk & Fusion Gala",
			desc: "Rajasthani manganiyar ensembles meet modern electric strings under illuminated sandstone arches.",
			category: "Festival", city: "Jaipur", venue: "Jawahar Kala Kendra Courtyard", gradient: gradAmber, imageURL: "/assets/events/jaipur-folk-fusion.jpg",
			badge: "Heritage", seatLayout: "THEATER", daysOut: 19, showtimes: concertShows,
			tiers: twoTheaterTiers(2499, 3799, 899, 1399),
		},
		{
			id: "evt_kabaddi_hyd", slug: "pro-kabaddi-hyderabad-finals", title: "Pro Kabaddi Arena Clash — Hyderabad",
			desc: "Full contact championship double-header around an illuminated central mat.",
			category: "Sports", city: "Hyderabad", venue: "Gachibowli Indoor Bowl", gradient: gradCoral, imageURL: "/assets/events/kabaddi-hyd-arena.jpg",
			badge: "Championship", seatLayout: "STADIUM_CENTER", daysOut: 17, showtimes: screeningShows,
			tiers: threeStadiumTiers(2999, 4699, 1499, 2399, 599, 999),
		},
		{
			id: "evt_nucleya_goa", slug: "nucleya-bass-drop-goa", title: "Nucleya — Raja Baja Sound System",
			desc: "Massive sub-bass drops and neon festival visuals at Goa's iconic open arena.",
			category: "Music", city: "Goa", venue: "Baga Grounds Bowl", gradient: gradCoral, imageURL: "/assets/events/nucleya-vagator.jpg",
			badge: "Late Night", seatLayout: "STADIUM_CENTER", daysOut: 20, showtimes: concertShows,
			tiers: threeStadiumTiers(3999, 6299, 1999, 3199, 999, 1599),
		},
		{
			id: "evt_sonu_kol", slug: "sonu-nigam-classics-kolkata", title: "Sonu Nigam — Golden Symphony",
			desc: "Live 40-piece orchestra celebrating three decades of Bollywood & classical hits.",
			category: "Music", city: "Kolkata", venue: "Netaji Indoor Bowl", gradient: gradAmber, imageURL: "/assets/events/sonu-nigam-kolkata.jpg",
			badge: "Classic", seatLayout: "STADIUM_CENTER", daysOut: 23, showtimes: concertShows,
			tiers: threeStadiumTiers(4999, 7799, 2399, 3799, 999, 1599),
		},
		{
			id: "evt_bassi_ggn", slug: "anubhav-bassi-kisi-ko-batana-mat", title: "Anubhav Singh Bassi — Fresh Hour",
			desc: "Brand-new hostel stories, courtroom tales, and nonstop laughs live in Gurugram.",
			category: "Comedy", city: "Gurugram", venue: "Kingdom Auditorium", gradient: gradSlate, imageURL: "/assets/events/bassi-kar-chala.jpg",
			badge: "Hot Ticket", seatLayout: "THEATER", daysOut: 5, showtimes: comedyShows,
			tiers: twoTheaterTiers(2299, 3599, 899, 1399),
		},
		{
			id: "evt_systems_hyd", slug: "hyderabad-distributed-systems-conf", title: "Distributed Systems & Kafka Day",
			desc: "Engineering war stories from high-throughput fintech and transactional outbox teams.",
			category: "Tech", city: "Hyderabad", venue: "HITEX Convention Center", gradient: gradSky, imageURL: "/assets/events/systems-scale-hyd.jpg",
			badge: "Architecture", seatLayout: "THEATER", daysOut: 24, showtimes: techShows,
			tiers: threeTheaterTiers(3499, 5299, 1799, 2799, 899, 1399),
		},
		{
			id: "evt_shreya_chn", slug: "shreya-ghoshal-all-hearts-chn", title: "Shreya Ghoshal — All Hearts Bowl",
			desc: "Multi-lingual live concert under a dramatic center-lit stage canopy in Chennai.",
			category: "Music", city: "Chennai", venue: "Nehru Indoor Stadium", gradient: gradCoral, imageURL: "/assets/events/shreya-chennai.jpg",
			badge: "Sold Fast", seatLayout: "STADIUM_CENTER", daysOut: 11, showtimes: concertShows,
			tiers: threeStadiumTiers(5499, 8499, 2699, 4199, 1199, 1899),
		},
		{
			id: "evt_karunesh_blr", slug: "karunesh-talwar-live-blr", title: "Karunesh Talwar — Pata Nahi Tour",
			desc: "Deadpan delivery and razor-sharp comedy set in Indiranagar's favourite theatre.",
			category: "Comedy", city: "Bengaluru", venue: "MLR Convention Centre", gradient: gradSlate, imageURL: "/assets/events/karunesh-blr.jpg",
			badge: "Critics Pick", seatLayout: "THEATER", daysOut: 7, showtimes: comedyShows,
			tiers: twoTheaterTiers(1299, 1999, 599, 899),
		},
		{
			id: "evt_isl_kochi", slug: "kochi-floodlit-football-night", title: "Kochi Football League Derby Bowl",
			desc: "Deafening stadium atmosphere under tropical night floodlights in Kochi.",
			category: "Sports", city: "Kochi", venue: "Kaloor International Bowl", gradient: gradCoral, imageURL: "/assets/events/kochi-football-night.jpg",
			badge: "Derby Night", seatLayout: "STADIUM_CENTER", daysOut: 12, showtimes: screeningShows,
			tiers: threeStadiumTiers(3499, 5499, 1599, 2499, 499, 899),
		},
		{
			id: "evt_llm_chn", slug: "chennai-applied-ai-builders-day", title: "Chennai Applied AI & Agents Summit",
			desc: "Hands-on LLM evaluation workshops, retrieval optimization, and inference latency tuning.",
			category: "Tech", city: "Chennai", venue: "IITM Research Auditorium", gradient: gradSky, imageURL: "/assets/events/chennai-llm-devday.jpg",
			badge: "AI Builders", seatLayout: "THEATER", daysOut: 25, showtimes: techShows,
			tiers: twoTheaterTiers(2499, 3899, 799, 1299),
		},
		{
			id: "evt_lucky_ali", slug: "lucky-ali-nandi-sunset-session", title: "Lucky Ali — Acoustic Sunset Session",
			desc: "Nostalgic evening breeze and soulful acoustic classics overlooking misty hills.",
			category: "Music", city: "Bengaluru", venue: "Nandi Valley Amphitheatre", gradient: gradAmber, imageURL: "/assets/events/lucky-ali-nandi.jpg",
			badge: "Sunset Live", seatLayout: "THEATER", daysOut: 15, showtimes: concertShows,
			tiers: twoTheaterTiers(3299, 4999, 1399, 2199),
		},
		{
			id: "evt_samay_del", slug: "samay-raina-chess-comedy-delhi", title: "Samay Raina — Comedy & Blitz Chess",
			desc: "Rapid blitz chess matches on giant LED boards paired with unapologetic stand-up.",
			category: "Comedy", city: "New Delhi", venue: "Talkatora Indoor Hall", gradient: gradSlate, imageURL: "/assets/events/samay-chess-comedy.jpg",
			badge: "Special Edition", seatLayout: "THEATER", daysOut: 8, showtimes: comedyShows,
			tiers: threeTheaterTiers(2499, 3899, 1299, 2099, 699, 1099),
		},
		{
			id: "evt_deccan_pune", slug: "deccan-folk-harvest-festival", title: "Deccan Folk & Fusion Carnival",
			desc: "Open-lawn twilight showcase blending folk instruments, brass bands, and indie vocalists.",
			category: "Festival", city: "Pune", venue: "Balewadi Festival Stadium", gradient: gradAmber, imageURL: "/assets/events/deccan-folk-carnival.jpg",
			badge: "Outdoor Fest", seatLayout: "STADIUM_CENTER", daysOut: 26, showtimes: concertShows,
			tiers: threeStadiumTiers(3299, 5199, 1699, 2699, 799, 1299),
		},
		{
			id: "evt_badminton_del", slug: "delhi-super-badminton-finals", title: "India Open Badminton Super Finals",
			desc: "Center-court championship Sunday surrounded by tiered arena seating.",
			category: "Sports", city: "New Delhi", venue: "IG Indoor Arena Bowl", gradient: gradSky, imageURL: "/assets/events/delhi-badminton-finals.jpg",
			badge: "Finals", seatLayout: "STADIUM_CENTER", daysOut: 18, showtimes: screeningShows,
			tiers: threeStadiumTiers(3999, 6299, 1899, 2999, 799, 1299),
		},
		{
			id: "evt_cloud_pune", slug: "pune-cloud-native-containers-day", title: "Pune Cloud Native & Containers Day",
			desc: "Kubernetes scaling patterns, eBPF observability, and multi-region failover sessions.",
			category: "Tech", city: "Pune", venue: "JW Convention Auditorium", gradient: gradSky, imageURL: "/assets/events/cloud-native-pune.jpg",
			badge: "Cloud Day", seatLayout: "THEATER", daysOut: 27, showtimes: techShows,
			tiers: twoTheaterTiers(2799, 4199, 999, 1499),
		},
		{
			id: "evt_wcmt_kochi", slug: "when-chai-met-toast-kochi", title: "When Chai Met Toast — Coastal Tour",
			desc: "Feel-good indie anthems, brass sections, and warm singalong choruses in Kochi.",
			category: "Music", city: "Kochi", venue: "Bolgatty Palace Lawns", gradient: gradCoral, imageURL: "/assets/events/chai-met-toast-kochi.jpg",
			badge: "Indie Live", seatLayout: "THEATER", daysOut: 14, showtimes: concertShows,
			tiers: twoTheaterTiers(2299, 3499, 899, 1399),
		},
		{
			id: "evt_harsh_chd", slug: "harsh-gujral-jo-bolta-hai-chd", title: "Harsh Gujral — Live in Chandigarh",
			desc: "High-octane crowd interactions and Punjabi humor in a packed theatre house.",
			category: "Comedy", city: "Chandigarh", venue: "Tagore Theatre", gradient: gradAmber, imageURL: "/assets/events/harsh-gujral-chd.jpg",
			badge: "Crowd Work", seatLayout: "THEATER", daysOut: 6, showtimes: comedyShows,
			tiers: twoTheaterTiers(1599, 2499, 599, 999),
		},
		{
			id: "evt_desert_jpr", slug: "jaipur-palace-sonic-fields", title: "Jaipur Palace Sonic Nights",
			desc: "Ambient electronica and synth-folk echoing across heritage fort courtyards at midnight.",
			category: "Festival", city: "Jaipur", venue: "Amer Valley Arena", gradient: gradAmber, imageURL: "/assets/events/desert-palace-sonic.jpg",
			badge: "Curated", seatLayout: "STADIUM_CENTER", daysOut: 29, showtimes: concertShows,
			tiers: threeStadiumTiers(5999, 9299, 2999, 4699, 1499, 2399),
		},
		{
			id: "evt_motogp_ggn", slug: "motogp-apex-fan-paddock-ggn", title: "Apex Motorsport Fan Paddock",
			desc: "Live race broadcast in 4K HDR with pit-stop simulator challenges and rider Q&A.",
			category: "Sports", city: "Gurugram", venue: "Ambience Track Arena", gradient: gradSlate, imageURL: "/assets/events/motogp-apex-ggn.jpg",
			badge: "Paddock", seatLayout: "THEATER", daysOut: 10, showtimes: screeningShows,
			tiers: twoTheaterTiers(1899, 2899, 699, 1099),
		},
		{
			id: "evt_imperial_del", slug: "imperial-broadway-musical-delhi", title: "Dastan-e-Hindustan — Grand Musical",
			desc: "Live costume theatre, rotating stage sets, and classical live ensemble.",
			category: "Theatre", city: "New Delhi", venue: "Kamani Auditorium", gradient: gradCoral, imageURL: "/assets/events/imperial-theatre-delhi.jpg",
			badge: "Musical", seatLayout: "THEATER", daysOut: 12, showtimes: theatreShows,
			tiers: threeTheaterTiers(3499, 5299, 1799, 2799, 799, 1299),
		},
		{
			id: "evt_rabindra_kol", slug: "rabindra-sadan-modern-play-kol", title: "Chitrangada — Contemporary Dance Drama",
			desc: "Choreographed theatrical retelling accompanied by live percussions and choral vocals.",
			category: "Theatre", city: "Kolkata", venue: "Rabindra Sadan Stage", gradient: gradSlate, imageURL: "/assets/events/rabindra-sadan-drama.jpg",
			badge: "Classic Stage", seatLayout: "THEATER", daysOut: 16, showtimes: theatreShows,
			tiers: twoTheaterTiers(1499, 2299, 499, 899),
		},
		{
			id: "evt_improv_blr", slug: "bengaluru-late-night-improv", title: "Bengaluru Midnight Jazz & Improv",
			desc: "Unscripted theatre games and live saxophone trio in an intimate velvet club.",
			category: "Theatre", city: "Bengaluru", venue: "Ranga Shankara Stage", gradient: gradAmber, imageURL: "/assets/events/bangalore-improv-night.jpg",
			badge: "Intimate", seatLayout: "THEATER", daysOut: 4, showtimes: comedyShows,
			tiers: twoTheaterTiers(1199, 1899, 499, 799),
		},
		{
			id: "evt_king_ahm", slug: "king-monopoly-moves-ahm", title: "King — New Life Arena Tour",
			desc: "High-energy hip-hop & pop showcase inside Ahmedabad's circular indoor arena.",
			category: "Music", city: "Ahmedabad", venue: "EKA Arena Bowl", gradient: gradCoral, imageURL: "/assets/events/king-champagne-ahm.jpg",
			badge: "Arena Tour", seatLayout: "STADIUM_CENTER", daysOut: 17, showtimes: concertShows,
			tiers: threeStadiumTiers(4299, 6799, 2199, 3499, 999, 1599),
		},
		{
			id: "evt_papon_kol", slug: "papon-east-folk-acoustic-kol", title: "Papon — East Folk Acoustic Night",
			desc: "Soulful Assamese folk ballads and orchestral strings in a warm theatre.",
			category: "Music", city: "Kolkata", venue: "Kala Mandir Auditorium", gradient: gradAmber, imageURL: "/assets/events/papon-east-acoustic.jpg",
			badge: "Acoustic", seatLayout: "THEATER", daysOut: 19, showtimes: concertShows,
			tiers: twoTheaterTiers(2499, 3899, 899, 1399),
		},
		{
			id: "evt_urooj_hyd", slug: "urooj-ashfaq-oh-no-hyderabad", title: "Urooj Ashfaq — Late Club Special",
			desc: "Edinburgh-winning stand-up comic brings crisp storytelling and dark observational wit.",
			category: "Comedy", city: "Hyderabad", venue: "Shilpakala Auditorium", gradient: gradSlate, imageURL: "/assets/events/urooj-hyderabad.jpg",
			badge: "Award Winner", seatLayout: "THEATER", daysOut: 9, showtimes: comedyShows,
			tiers: twoTheaterTiers(1399, 2199, 599, 949),
		},
		{
			id: "evt_delhi_sonic", slug: "delhi-street-food-sonic-fest", title: "Delhi Lantern Food & Indie Fest",
			desc: "Craft pop-up kitchens, lantern walkways, and back-to-back live indie sets.",
			category: "Festival", city: "New Delhi", venue: "JLN Gate 14 Grounds", gradient: gradAmber, imageURL: "/assets/events/delhi-street-sonic.jpg",
			badge: "Weekend Fest", seatLayout: "STADIUM_CENTER", daysOut: 13, showtimes: concertShows,
			tiers: threeStadiumTiers(2499, 3999, 1299, 2099, 599, 999),
		},
		{
			id: "evt_chess_chn", slug: "chennai-grandmasters-masters-hall", title: "Chennai Chess Grandmasters Live",
			desc: "Watch top GMs clash live on stage with live engine analysis and commentary.",
			category: "Sports", city: "Chennai", venue: "Anna Centenary Hall", gradient: gradSky, imageURL: "/assets/events/chennai-chess-masters.jpg",
			badge: "Grandmasters", seatLayout: "THEATER", daysOut: 21, showtimes: techShows,
			tiers: twoTheaterTiers(1999, 2999, 699, 1099),
		},
		{
			id: "evt_devsec_ggn", slug: "gurugram-production-infra-con", title: "Gurugram Production Infra & Security Con",
			desc: "Zero-trust service mesh, rate limiters at 100K RPS, and chaos engineering talks.",
			category: "Tech", city: "Gurugram", venue: "CyberHub Convention Hall", gradient: gradSky, imageURL: "/assets/events/gurugram-infra-con.jpg",
			badge: "Infra Con", seatLayout: "THEATER", daysOut: 23, showtimes: techShows,
			tiers: twoTheaterTiers(2999, 4499, 1099, 1699),
		},
		{
			id: "evt_divine_pune", slug: "pune-gully-stadium-hiphop", title: "Gully Hip-Hop Stadium Takeover",
			desc: "Explosive 360-degree center runway rap concert with fireworks and special guest cyphers.",
			category: "Music", city: "Pune", venue: "Shree Shiv Chhatrapati Bowl", gradient: gradCoral, imageURL: "/assets/events/pune-gully-stadium.jpg",
			badge: "Arena Live", seatLayout: "STADIUM_CENTER", daysOut: 15, showtimes: concertShows,
			tiers: threeStadiumTiers(3999, 6299, 1999, 3199, 899, 1499),
		},
		{
			id: "evt_hamlet_chn", slug: "madras-players-hamlet-stage", title: "The Madras Players — Hamlet Reimagined",
			desc: "Atmospheric minimalist lighting, live cello underscore, and gripping ensemble acting.",
			category: "Theatre", city: "Chennai", venue: "Museum Theatre Egmore", gradient: gradSlate, imageURL: "/assets/events/madras-stage-hamlet.jpg",
			badge: "Theatre", seatLayout: "THEATER", daysOut: 20, showtimes: theatreShows,
			tiers: twoTheaterTiers(1299, 1999, 499, 799),
		},
		{
			id: "evt_goa_solstice", slug: "goa-solstice-sunset-finale", title: "Solstice Sunset Finale — Goa Bowl",
			desc: "Closing-night electronic & percussion celebration as waves crash below the stage.",
			category: "Festival", city: "Goa", venue: "Morjim Beach Amphitheatre", gradient: gradCoral, imageURL: "/assets/events/goa-solstice-finale.jpg",
			badge: "Season Finale", seatLayout: "STADIUM_CENTER", daysOut: 30, showtimes: concertShows,
			tiers: threeStadiumTiers(4999, 7999, 2499, 3899, 1199, 1899),
		},
	}
	return catalog
}

