//go:build ignore

package main

import (
	"encoding/json"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/kwisnia/inzynierka-backend/internal/api/dashboard/activity"
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/api/user/userschema"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"github.com/kwisnia/inzynierka-backend/pkg/crypto"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not loaded (%v); using environment variables", err)
	}
	database.SetupDB()
	db := database.DB

	genres := []schema.Genre{
		{EnumCategory: schema.EnumCategory{ID: 12, Name: "Role-playing (RPG)"}},
		{EnumCategory: schema.EnumCategory{ID: 31, Name: "Adventure"}},
		{EnumCategory: schema.EnumCategory{ID: 32, Name: "Indie"}},
		{EnumCategory: schema.EnumCategory{ID: 15, Name: "Strategy"}},
		{EnumCategory: schema.EnumCategory{ID: 9, Name: "Puzzle"}},
		{EnumCategory: schema.EnumCategory{ID: 13, Name: "Simulator"}},
		{EnumCategory: schema.EnumCategory{ID: 25, Name: "Hack and slash/Beat 'em up"}},
	}
	for _, g := range genres {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&g).Error; err != nil {
			log.Fatalf("seed genre %s: %v", g.Name, err)
		}
	}

	platforms := []schema.Platform{
		{ID: 6, Name: "PC (Microsoft Windows)", Abbreviation: "PC", Generation: 0, Slug: "win", IGDBUrl: "https://www.igdb.com/platforms/win"},
		{ID: 48, Name: "PlayStation 4", Abbreviation: "PS4", Generation: 8, Slug: "ps4--1", IGDBUrl: "https://www.igdb.com/platforms/ps4--1"},
		{ID: 167, Name: "PlayStation 5", Abbreviation: "PS5", Generation: 9, Slug: "ps5", IGDBUrl: "https://www.igdb.com/platforms/ps5"},
		{ID: 169, Name: "Xbox Series X|S", Abbreviation: "Series X|S", Generation: 9, Slug: "series-x", IGDBUrl: "https://www.igdb.com/platforms/series-x"},
		{ID: 130, Name: "Nintendo Switch", Abbreviation: "Switch", Generation: 8, Slug: "switch", IGDBUrl: "https://www.igdb.com/platforms/switch"},
	}
	for _, p := range platforms {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&p).Error; err != nil {
			log.Fatalf("seed platform %s: %v", p.Name, err)
		}
	}

	companies := []schema.Company{
		{Model: gorm.Model{ID: 908}, Name: "CD PROJEKT RED", Slug: "cd-projekt-red", StartDate: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/cd-projekt-red"},
		{Model: gorm.Model{ID: 1012}, Name: "FromSoftware", Slug: "fromsoftware", StartDate: time.Date(1986, 11, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/fromsoftware"},
		{Model: gorm.Model{ID: 1705}, Name: "Larian Studios", Slug: "larian-studios", StartDate: time.Date(1996, 1, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/larian-studios"},
		{Model: gorm.Model{ID: 2376}, Name: "Supergiant Games", Slug: "supergiant-games", StartDate: time.Date(2009, 1, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/supergiant-games"},
		{Model: gorm.Model{ID: 7772}, Name: "Team Cherry", Slug: "team-cherry", StartDate: time.Date(2014, 1, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/team-cherry"},
		{Model: gorm.Model{ID: 139}, Name: "Rockstar Games", Slug: "rockstar-games", StartDate: time.Date(1998, 12, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/rockstar-games"},
		{Model: gorm.Model{ID: 56}, Name: "Valve", Slug: "valve", StartDate: time.Date(1996, 8, 24, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/valve"},
		{Model: gorm.Model{ID: 8511}, Name: "ConcernedApe", Slug: "concernedape", StartDate: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/concernedape"},
		{Model: gorm.Model{ID: 907}, Name: "Santa Monica Studio", Slug: "santa-monica-studio", StartDate: time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/santa-monica-studio"},
		{Model: gorm.Model{ID: 70}, Name: "Nintendo EPD", Slug: "nintendo-epd", StartDate: time.Date(2015, 9, 16, 0, 0, 0, 0, time.UTC), IGDBUrl: "https://www.igdb.com/companies/nintendo-epd"},
	}
	for _, c := range companies {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&c).Error; err != nil {
			log.Fatalf("seed company %s: %v", c.Name, err)
		}
	}

	type gameSeed struct {
		id         uint
		slug       string
		name       string
		aggRating  float64
		aggCount   int
		release    time.Time
		coverID    string
		screenshot string
		videoID    string
		summary    string
		storyline  string
		genreIDs   []uint
		platIDs    []uint
		companyID  uint
	}

	seeds := []gameSeed{
		{1942, "the-witcher-3-wild-hunt", "The Witcher 3: Wild Hunt", 93.4, 42, time.Date(2015, 5, 19, 0, 0, 0, 0, time.UTC), "co1wyy", "sc6a7y", "c0i88t0C8ug", "RPG set in a dark fantasy open world where monster slayer Geralt searches for Ciri.", "Across war-torn Northern Kingdoms, Geralt faces the Wild Hunt while navigating political intrigue.", []uint{12, 31}, []uint{6, 48, 167, 130}, 908},
		{119133, "elden-ring", "Elden Ring", 95.8, 38, time.Date(2022, 2, 25, 0, 0, 0, 0, time.UTC), "co4jni", "sce591", "E3Huy2cdih0", "An action RPG set in the Lands Between created by Hidetaka Miyazaki and George R. R. Martin.", "Rise, Tarnished, and be guided by grace to brandish the power of the Elden Ring.", []uint{12, 31}, []uint{6, 48, 167, 169}, 1012},
		{119171, "baldurs-gate-3", "Baldur's Gate 3", 96.2, 31, time.Date(2023, 8, 3, 0, 0, 0, 0, time.UTC), "co670h", "sce6q4", "1T22wNvoJBI", "Story-rich party-based RPG set in the Dungeons & Dragons Forgotten Realms.", "Infected with a Mind Flayer parasite, gather companions and forge alliances across Faerun.", []uint{12, 15, 31}, []uint{6, 167, 169}, 1705},
		{113112, "hades", "Hades", 93.1, 29, time.Date(2020, 9, 17, 0, 0, 0, 0, time.UTC), "co39vc", "sc6j6u", "91t0ha9x0AE", "Rogue-like dungeon crawler where you defy the god of the dead as Zagreus.", "Battle out of the Underworld with Olympian boons and uncover family secrets.", []uint{12, 25, 32}, []uint{6, 48, 167, 130}, 2376},
		{14593, "hollow-knight", "Hollow Knight", 90.5, 24, time.Date(2017, 2, 24, 0, 0, 0, 0, time.UTC), "co1rgi", "sc6386", "UAO2urG23S4", "Classic 2D hand-drawn action adventure across the ruined insect kingdom of Hallownest.", "Descend beneath Dirtmouth to unravel ancient mysteries and battle corrupted bugs.", []uint{31, 32}, []uint{6, 48, 130}, 7772},
		{25076, "red-dead-redemption-2", "Red Dead Redemption 2", 95.4, 44, time.Date(2018, 10, 26, 0, 0, 0, 0, time.UTC), "co1q1f", "sc5b4l", "eaW0tYpxyp0", "Epic tale of outlaw life in America's unforgiving heartland at the dawn of the modern age.", "Arthur Morgan and the Van der Linde gang flee across the frontier as lawmen close in.", []uint{31}, []uint{6, 48}, 139},
		{1877, "cyberpunk-2077", "Cyberpunk 2077", 86.2, 39, time.Date(2020, 12, 10, 0, 0, 0, 0, time.UTC), "co7497", "sc6t4g", "8X2kIfS6fb8", "Open-world action-adventure RPG set in megalopolis Night City.", "As mercenary V, chase a one-of-a-kind implant that is the key to immortality.", []uint{12, 31}, []uint{6, 48, 167, 169}, 908},
		{72, "portal-2", "Portal 2", 94.6, 36, time.Date(2011, 4, 19, 0, 0, 0, 0, time.UTC), "co1rs4", "sc5b04", "tax4e4hBBZc", "First-person puzzle-platformer featuring co-op campaigns and Aperture Science test chambers.", "Chell awakens decades later inside a decaying Aperture facility overseen by GLaDOS.", []uint{9, 31}, []uint{6, 130}, 56},
		{17000, "stardew-valley", "Stardew Valley", 89.2, 21, time.Date(2016, 2, 26, 0, 0, 0, 0, time.UTC), "xrpmydnu9rpxvxfjkiu7", "sc5r1p", "ot7uXNQskhs", "Open-ended country-life RPG where you restore your grandfather's overgrown farm.", "Leave city life behind, grow crops, raise animals, and befriend Pelican Town.", []uint{12, 13, 32}, []uint{6, 48, 130}, 8511},
		{19560, "god-of-war--1", "God of War", 94.1, 40, time.Date(2018, 4, 20, 0, 0, 0, 0, time.UTC), "co1tmu", "sc5r6x", "K0u_kAWLJOA", "Kratos and his son Atreus embark on a deeply personal journey through the Norse realms.", "Living as a man outside the shadow of the gods, Kratos must guide Atreus to the highest peak.", []uint{31, 25}, []uint{6, 48, 167}, 907},
		{11133, "dark-souls-iii", "Dark Souls III", 89.7, 30, time.Date(2016, 3, 24, 0, 0, 0, 0, time.UTC), "co1vcf", "sc5k8u", "_zDZYrIUgKE", "Action RPG set in the crumbling kingdom of Lothric as the fire fades.", "As the Ashen One, seek the Lords of Cinder and return them to their thrones.", []uint{12, 31}, []uint{6, 48}, 1012},
		{7346, "the-legend-of-zelda-breath-of-the-wild", "The Legend of Zelda: Breath of the Wild", 96.8, 35, time.Date(2017, 3, 3, 0, 0, 0, 0, time.UTC), "co3p2d", "sc6a83", "zw47_q9wbBE", "Open-air adventure across Hyrule where Link awakens from a 100-year slumber.", "Explore shrines, tame horses, and defeat Calamity Ganon in any order you choose.", []uint{31, 9}, []uint{130}, 70},
	}

	for _, s := range seeds {
		var existing schema.Game
		if err := db.Where("slug = ?", s.slug).First(&existing).Error; err == nil {
			continue
		}
		var gs []schema.Genre
		for _, gid := range s.genreIDs {
			gs = append(gs, schema.Genre{EnumCategory: schema.EnumCategory{ID: gid}})
		}
		var ps []schema.Platform
		for _, pid := range s.platIDs {
			ps = append(ps, schema.Platform{ID: pid})
		}
		g := schema.Game{
			Model:                 gorm.Model{ID: s.id},
			Slug:                  s.slug,
			Name:                  s.name,
			CategoryID:            0,
			AggregatedRating:      s.aggRating,
			AggregatedRatingCount: s.aggCount,
			FirstReleaseDate:      s.release,
			Summary:               s.summary,
			Storyline:             s.storyline,
			IGDBUrl:               "https://www.igdb.com/games/" + s.slug,
			Cover: schema.Cover{
				Image: schema.Image{
					Width:   264,
					Height:  352,
					ImageID: s.coverID,
					URL:     "//images.igdb.com/igdb/image/upload/t_thumb/" + s.coverID + ".jpg",
				},
			},
			Screenshots: []schema.Screenshot{
				{
					Image: schema.Image{
						Width:   1920,
						Height:  1080,
						ImageID: s.screenshot,
						URL:     "//images.igdb.com/igdb/image/upload/t_thumb/" + s.screenshot + ".jpg",
					},
				},
			},
			Videos: []schema.GameVideo{
				{Video: schema.Video{VideoID: s.videoID, Name: "Official Trailer"}},
			},
			Genres:    gs,
			Platforms: ps,
			InvolvedCompanies: []schema.InvolvedCompany{
				{CompanyID: s.companyID, Developer: true, Publisher: true},
			},
		}
		if err := db.Create(&g).Error; err != nil {
			log.Fatalf("seed game %s: %v", s.name, err)
		}
	}

	similarPairs := []schema.GameSimilarGame{
		{GameID: 119133, SimilarGameID: 11133},
		{GameID: 1942, SimilarGameID: 1877},
		{GameID: 1942, SimilarGameID: 119171},
		{GameID: 113112, SimilarGameID: 14593},
		{GameID: 19560, SimilarGameID: 25076},
	}
	for _, pair := range similarPairs {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&pair).Error; err != nil {
			log.Fatalf("seed similar pair: %v", err)
		}
	}

	alice := ensureUser(db, "alice", "Alice", "RPG and indie fan testing GamePark.")
	bob := ensureUser(db, "bob", "Bob", "Soulslike enjoyer and co-op partner.")

	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&userschema.Following{
		UserID:   alice.ID,
		Followed: bob.ID,
	}).Error; err != nil {
		log.Fatalf("seed follow: %v", err)
	}

	var listCount int64
	db.Model(&schema.GameList{}).Where("owner = ?", alice.ID).Count(&listCount)
	if listCount == 0 {
		list := schema.GameList{
			Name:        "All-Time Favorites",
			Description: "Top RPGs and indies to replay",
			Owner:       alice.ID,
			Games: []schema.Game{
				{Model: gorm.Model{ID: 119133}},
				{Model: gorm.Model{ID: 119171}},
				{Model: gorm.Model{ID: 113112}},
			},
		}
		if err := db.Create(&list).Error; err != nil {
			log.Fatalf("seed list: %v", err)
		}
	}

	platPC := uint(6)
	platPS5 := uint(167)
	reviewID := ensureReview(db, bob.ID, "elden-ring", 9.5, "Masterpiece of exploration", "Every corner of the Lands Between rewards curiosity. Boss design is unforgettable.", &platPC, 1)
	ensureReview(db, alice.ID, "hades", 9.0, "One more run!", "Tight combat, fantastic voice acting, and story progression that makes dying fun.", &platPC, 2)
	ensureReview(db, bob.ID, "baldurs-gate-3", 9.8, "Peak reactive RPG", "Choices genuinely reshape entire acts and companion arcs.", &platPS5, 1)

	ensureActivity(db, bob.ID, activity.NewReview, map[string]any{"reviewID": reviewID})

	discBody := `<p>What build are you running for Shadow of the Erdtree?</p><p><span data-spoiler="">Blasphemous Blade + mimic tear still melts bosses.</span></p><div data-youtube-video=""><iframe src="https://www.youtube.com/embed/E3Huy2cdih0" width="640" height="360" allowfullscreen="true"></iframe></div>`
	discID := ensureDiscussion(db, bob.ID, "elden-ring", "Favorite DLC builds & spoiler discussion", discBody)
	ensureActivity(db, bob.ID, activity.NewDiscussion, map[string]any{"discussionID": discID})

	postID := ensurePost(db, bob.ID, discID, nil, "<p>Pure Dexterity with Backhand Blade feels incredible in the early zones.</p>")
	ensurePost(db, alice.ID, discID, &postID, "<p>Agreed! The Ash of War dodge window is super forgiving.</p>")
	ensureActivity(db, bob.ID, activity.NewPost, map[string]any{"discussionID": discID, "postID": postID})

	var msgCount int64
	db.Model(&userschema.Message{}).Where("(sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)", alice.ID, bob.ID, bob.ID, alice.ID).Count(&msgCount)
	if msgCount == 0 {
		msgs := []userschema.Message{
			{SenderID: bob.ID, ReceiverID: alice.ID, Content: "Hey Alice! Ready for some Portal 2 co-op tonight?"},
			{SenderID: alice.ID, ReceiverID: bob.ID, Content: "Definitely! Just wrapping up a Hades run first."},
		}
		for _, m := range msgs {
			if err := db.Create(&m).Error; err != nil {
				log.Fatalf("seed message: %v", err)
			}
		}
	}

	log.Println("Dev seed data applied successfully!")
}

func ensureUser(db *gorm.DB, username, displayName, bio string) userschema.User {
	var existing userschema.User
	if err := db.Where("LOWER(username) = ?", username).First(&existing).Error; err == nil {
		return existing
	}
	u := userschema.User{
		Username: username,
		Password: crypto.HashAndSalt("Password123!"),
		UserProfile: userschema.UserProfile{
			DisplayName: displayName,
			Bio:         bio,
		},
		UserFeatureUnlock: userschema.UserFeatureUnlock{
			Avatar: true,
			Banner: true,
		},
	}
	if err := db.Create(&u).Error; err != nil {
		log.Fatalf("seed user %s: %v", username, err)
	}
	return u
}

func ensureReview(db *gorm.DB, userID uint, gameSlug string, rating float64, title, body string, platformID *uint, completionID uint) uint {
	var existing schema.GameReview
	if err := db.Where("creator = ? AND game = ?", userID, gameSlug).First(&existing).Error; err == nil {
		return existing.ID
	}
	r := schema.GameReview{
		Game:             gameSlug,
		Creator:          userID,
		Rating:           rating,
		Title:            title,
		Body:             body,
		ContainsSpoilers: false,
		PlatformID:       platformID,
		GameCompletionID: completionID,
	}
	if err := db.Create(&r).Error; err != nil {
		log.Fatalf("seed review %s: %v", gameSlug, err)
	}
	return r.ID
}

func ensureDiscussion(db *gorm.DB, userID uint, gameSlug, title, body string) uint {
	var existing schema.GameDiscussion
	if err := db.Where("creator_id = ? AND game = ? AND title = ?", userID, gameSlug, title).First(&existing).Error; err == nil {
		return existing.ID
	}
	d := schema.GameDiscussion{
		CreatorID: userID,
		Game:      gameSlug,
		Title:     title,
		Body:      body,
	}
	if err := db.Create(&d).Error; err != nil {
		log.Fatalf("seed discussion %s: %v", title, err)
	}
	return d.ID
}

func ensurePost(db *gorm.DB, userID uint, discussionID uint, originalPostID *uint, body string) uint {
	var existing schema.DiscussionPost
	q := db.Where("creator_id = ? AND discussion_id = ? AND body = ?", userID, discussionID, body)
	if err := q.First(&existing).Error; err == nil {
		return existing.ID
	}
	p := schema.DiscussionPost{
		CreatorID:      userID,
		DiscussionID:   discussionID,
		OriginalPostID: originalPostID,
		Body:           body,
	}
	if err := db.Create(&p).Error; err != nil {
		log.Fatalf("seed post: %v", err)
	}
	return p.ID
}

func ensureActivity(db *gorm.DB, userID uint, actType activity.ActivityType, payload map[string]any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		log.Fatalf("marshal activity: %v", err)
	}
	var count int64
	db.Model(&activity.UserActivity{}).Where("user_id = ? AND activity = ? AND activity_data::text = ?", userID, actType, string(raw)).Count(&count)
	if count > 0 {
		return
	}
	a := activity.UserActivity{
		UserID:       userID,
		Activity:     actType,
		ActivityData: datatypes.JSON(raw),
	}
	if err := db.Create(&a).Error; err != nil {
		log.Fatalf("seed activity: %v", err)
	}
}
