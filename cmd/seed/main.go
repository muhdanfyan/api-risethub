package main

import (
	"log"

	"github.com/muhdanfyan/api-risethub/internal/config"
	"github.com/muhdanfyan/api-risethub/internal/database"
	"github.com/muhdanfyan/api-risethub/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}

	log.Println("🌱 Starting database seeding...")

	// Seed Users
	seedUsers()

	// Seed Courses
	seedCourses()

	// Seed Research Locations
	seedLocations()

	// Seed Testimonials
	seedTestimonials()

	// Seed Research Permits
	seedPermits()

	log.Println("✅ Database seeding completed!")
}

func seedUsers() {
	log.Println("👤 Seeding users...")

	password, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	users := []models.User{
		{Email: "admin@risethub.id", Password: string(password), FullName: "Admin RisetHub", Role: "admin", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Admin"},
		{Email: "sarah@risethub.id", Password: string(password), FullName: "Dr. Sarah Johnson", Role: "instructor", AvatarURL: "https://images.pexels.com/photos/774909/pexels-photo-774909.jpeg?auto=compress&cs=tinysrgb&w=200"},
		{Email: "ahmad@risethub.id", Password: string(password), FullName: "Prof. Ahmad Rahman", Role: "instructor", AvatarURL: "https://images.pexels.com/photos/2379004/pexels-photo-2379004.jpeg?auto=compress&cs=tinysrgb&w=200"},
		{Email: "maria@risethub.id", Password: string(password), FullName: "Dr. Maria Chen", Role: "instructor", AvatarURL: "https://images.pexels.com/photos/1239291/pexels-photo-1239291.jpeg?auto=compress&cs=tinysrgb&w=200"},
		{Email: "james@risethub.id", Password: string(password), FullName: "Dr. James Wilson", Role: "instructor", AvatarURL: "https://images.pexels.com/photos/1516680/pexels-photo-1516680.jpeg?auto=compress&cs=tinysrgb&w=200"},
		{Email: "student@risethub.id", Password: string(password), FullName: "Student Demo", Role: "student", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Student"},
		{Email: "researcher@risethub.id", Password: string(password), FullName: "Researcher Demo", Role: "researcher", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Researcher"},
	}

	for _, user := range users {
		var existing models.User
		if err := database.DB.Where("email = ?", user.Email).First(&existing).Error; err != nil {
			database.DB.Create(&user)
			log.Printf("  ✓ Created user: %s", user.Email)
		} else {
			log.Printf("  - User exists: %s", user.Email)
		}
	}
}

func seedCourses() {
	log.Println("📚 Seeding courses...")

	courses := []models.Course{
		{
			Title:         "Strategic Foresight: Foundations and Applications",
			Slug:          "strategic-foresight-fundamentals",
			Description:   "Master the art of strategic foresight and learn how to anticipate future trends, analyze complex systems, and make informed decisions for long-term planning.",
			ThumbnailURL:  "https://images.pexels.com/photos/3184292/pexels-photo-3184292.jpeg?auto=compress&cs=tinysrgb&w=800",
			Price:         299000,
			IsFree:        false,
			Category:      "Tech",
			Level:         "intermediate",
			Rating:        4.8,
			TotalStudents: 1243,
			DurationHours: 12,
			IsHighlighted: true,
		},
		{
			Title:         "Social Research for Greatest Impact",
			Slug:          "data-science-research-methods",
			Description:   "Learn cutting-edge data science research methodologies, from experimental design to statistical analysis.",
			ThumbnailURL:  "https://images.pexels.com/photos/590022/pexels-photo-590022.jpeg?auto=compress&cs=tinysrgb&w=800",
			Price:         0,
			IsFree:        true,
			Category:      "Social",
			Level:         "intermediate",
			Rating:        4.9,
			TotalStudents: 2891,
			DurationHours: 15,
			IsHighlighted: true,
		},
		{
			Title:         "Qualitative Research Masterclass",
			Slug:          "qualitative-research-masterclass",
			Description:   "Deep dive into qualitative research methods including interviews, focus groups, and thematic analysis.",
			ThumbnailURL:  "https://images.pexels.com/photos/3184339/pexels-photo-3184339.jpeg?auto=compress&cs=tinysrgb&w=800",
			Price:         199000,
			IsFree:        false,
			Category:      "Psychology",
			Level:         "beginner",
			Rating:        4.7,
			TotalStudents: 1567,
			DurationHours: 10,
			IsHighlighted: false,
		},
		{
			Title:         "Research Ethics & Compliance",
			Slug:          "research-ethics-compliance",
			Description:   "Navigate the complex landscape of research ethics, IRB processes, and informed consent.",
			ThumbnailURL:  "https://images.pexels.com/photos/5668772/pexels-photo-5668772.jpeg?auto=compress&cs=tinysrgb&w=800",
			Price:         149000,
			IsFree:        false,
			Category:      "Health",
			Level:         "beginner",
			Rating:        4.6,
			TotalStudents: 892,
			DurationHours: 8,
			IsHighlighted: false,
		},
		{
			Title:         "Mixed Methods for Health and Psychology",
			Slug:          "mixed-methods-research",
			Description:   "Learn how to effectively combine qualitative and quantitative approaches for comprehensive research.",
			ThumbnailURL:  "https://images.pexels.com/photos/3184360/pexels-photo-3184360.jpeg?auto=compress&cs=tinysrgb&w=800",
			Price:         0,
			IsFree:        true,
			Category:      "Health",
			Level:         "advanced",
			Rating:        4.8,
			TotalStudents: 1456,
			DurationHours: 14,
			IsHighlighted: true,
		},
		{
			Title:         "Academic Writing and Publication Strategy",
			Slug:          "academic-writing-publication",
			Description:   "Master the art of writing high-impact research papers and navigating the peer-review process.",
			ThumbnailURL:  "https://images.pexels.com/photos/4068314/pexels-photo-4068314.jpeg?auto=compress&cs=tinysrgb&w=800",
			Price:         179000,
			IsFree:        false,
			Category:      "Education",
			Level:         "intermediate",
			Rating:        4.5,
			TotalStudents: 734,
			DurationHours: 9,
			IsHighlighted: false,
		},
		{
			Title:         "Securing Research Funding and Grants",
			Slug:          "research-funding-grants",
			Description:   "Learn how to find grant opportunities and write winning research proposals for national and international funding.",
			ThumbnailURL:  "https://images.pexels.com/photos/3184338/pexels-photo-3184338.jpeg?auto=compress&cs=tinysrgb&w=800",
			Price:         249000,
			IsFree:        false,
			Category:      "Strategy",
			Level:         "intermediate",
			Rating:        4.7,
			TotalStudents: 543,
			DurationHours: 6,
			IsHighlighted: false,
		},
	}

	for _, course := range courses {
		var existing models.Course
		if err := database.DB.Where("slug = ?", course.Slug).First(&existing).Error; err != nil {
			database.DB.Create(&course)
			log.Printf("  ✓ Created course: %s", course.Title)
		} else {
			log.Printf("  - Course exists: %s", course.Title)
		}
	}
}

func seedLocations() {
	log.Println("📍 Seeding research locations...")

	locations := []models.ResearchLocation{
		{
			Name:         "Pusat Penelitian Biologi LIPI",
			Category:     "Research Institute",
			Description:  "Leading biological research center with extensive facilities for biodiversity, molecular biology, and environmental studies.",
			Address:      "Jl. Raya Jakarta-Bogor KM 46",
			City:         "Cibinong",
			Province:     "Jawa Barat",
			ContactEmail: "research@biology.lipi.go.id",
			ContactPhone: "+62 21 8765432",
			WebsiteURL:   "https://biology.lipi.go.id",
			ImageURL:     "https://images.pexels.com/photos/2280571/pexels-photo-2280571.jpeg?auto=compress&cs=tinysrgb&w=800",
			Requirements: "Research proposal, institutional letter, insurance coverage, ethics clearance for biological samples",
		},
		{
			Name:         "Laboratorium Data Science Universitas Indonesia",
			Category:     "University",
			Description:  "State-of-the-art data science lab equipped with high-performance computing clusters and AI research facilities.",
			Address:      "Kampus UI Depok",
			City:         "Depok",
			Province:     "Jawa Barat",
			ContactEmail: "dslab@ui.ac.id",
			ContactPhone: "+62 21 7863479",
			WebsiteURL:   "https://cs.ui.ac.id/dslab",
			ImageURL:     "https://images.pexels.com/photos/1181675/pexels-photo-1181675.jpeg?auto=compress&cs=tinysrgb&w=800",
			Requirements: "Student/researcher ID, research proposal, data handling agreement, faculty supervisor approval",
		},
		{
			Name:         "Balai Konservasi Taman Nasional Komodo",
			Category:     "Conservation",
			Description:  "Wildlife conservation center focusing on Komodo dragon research and marine biodiversity studies.",
			Address:      "Labuan Bajo",
			City:         "Manggarai Barat",
			Province:     "Nusa Tenggara Timur",
			ContactEmail: "research@komodo.go.id",
			ContactPhone: "+62 385 41238",
			ImageURL:     "https://images.pexels.com/photos/1619461/pexels-photo-1619461.jpeg?auto=compress&cs=tinysrgb&w=800",
			Requirements: "Research permit from KLHK, field research insurance, local guide requirement, conservation fee",
		},
		{
			Name:         "Innovation Hub Bandung",
			Category:     "Innovation Center",
			Description:  "Collaborative space for technology and social innovation research with prototyping facilities.",
			Address:      "Jl. Ganesha No. 10",
			City:         "Bandung",
			Province:     "Jawa Barat",
			ContactEmail: "hello@innovationhub-bdg.id",
			ContactPhone: "+62 22 2501234",
			WebsiteURL:   "https://innovationhub-bdg.id",
			ImageURL:     "https://images.pexels.com/photos/3184357/pexels-photo-3184357.jpeg?auto=compress&cs=tinysrgb&w=800",
			Requirements: "Project proposal, collaboration agreement, space booking, insurance",
		},
		{
			Name:         "Arsip Nasional Republik Indonesia",
			Category:     "Archive",
			Description:  "National archive with historical documents, colonial records, and cultural heritage materials.",
			Address:      "Jl. Ampera Raya No. 7",
			City:         "Jakarta Selatan",
			Province:     "DKI Jakarta",
			ContactEmail: "layanan@anri.go.id",
			ContactPhone: "+62 21 7805851",
			WebsiteURL:   "https://anri.go.id",
			ImageURL:     "https://images.pexels.com/photos/159711/books-bookstore-book-reading-159711.jpeg?auto=compress&cs=tinysrgb&w=800",
			Requirements: "Research letter, ID card, registration form, material handling guidelines compliance",
		},
		{
			Name:         "Pusat Studi Lingkungan Hidup UGM",
			Category:     "University",
			Description:  "Environmental studies center specializing in climate change, sustainability, and natural resource management.",
			Address:      "Sekip Utara, Bulaksumur",
			City:         "Yogyakarta",
			Province:     "DI Yogyakarta",
			ContactEmail: "pslh@ugm.ac.id",
			ContactPhone: "+62 274 6492340",
			WebsiteURL:   "https://pslh.ugm.ac.id",
			ImageURL:     "https://images.pexels.com/photos/1108572/pexels-photo-1108572.jpeg?auto=compress&cs=tinysrgb&w=800",
			Requirements: "Research proposal, faculty recommendation, ethics approval, field work plan",
		},
	}

	for _, loc := range locations {
		var existing models.ResearchLocation
		if err := database.DB.Where("name = ?", loc.Name).First(&existing).Error; err != nil {
			database.DB.Create(&loc)
			log.Printf("  ✓ Created location: %s", loc.Name)
		} else {
			log.Printf("  - Location exists: %s", loc.Name)
		}
	}
}

func seedTestimonials() {
	log.Println("💬 Seeding testimonials...")

	// Get users for testimonials
	var users []models.User
	database.DB.Find(&users)

	if len(users) == 0 {
		log.Println("  ⚠ No users found, skipping testimonials")
		return
	}

	testimonials := []models.Testimonial{
		{
			UserID:     users[0].ID,
			Content:    "RisetHub adalah langkah maju bagi ekosistem riset Indonesia. Platform ini mempermudah kolaborasi antara peneliti dan sektor industri secara transparan.",
			Rating:     5,
			IsFeatured: true,
		},
		{
			UserID:     users[0].ID,
			Content:    "Sebagai komunitas pengembang, kami melihat RisetHub sebagai jembatan penting untuk menerapkan hasil riset ke dalam solusi teknologi praktis.",
			Rating:     5,
			IsFeatured: true,
		},
		{
			UserID:     users[0].ID,
			Content:    "Ide-ide riset yang cemerlang membutuhkan wadah untuk disebarluaskan. RisetHub memberikan ruang bagi peneliti untuk berbagi dampak dari karya mereka.",
			Rating:     5,
			IsFeatured: true,
		},
		{
			UserID:     users[0].ID,
			Content:    "Mahasiswa dan dosen kami sangat terbantu dengan akses ke direktori lokasi riset dan kemudahan manajemen perizinan yang ditawarkan RisetHub.",
			Rating:     5,
			IsFeatured: true,
		},
		{
			UserID:     users[0].ID,
			Content:    "Standardisasi proses riset adalah kunci. RisetHub membantu organisasi profesi kami dalam menjaga kualitas penelitian di bidang medis.",
			Rating:     5,
			IsFeatured: true,
		},
		{
			UserID:     users[0].ID,
			Content:    "Potensi ekonomi di Indonesia Timur sangat besar. RisetHub membantu pelaku bisnis mendapatkan data riset yang relevan untuk ekspansi usaha.",
			Rating:     5,
			IsFeatured: true,
		},
	}

	for i, testi := range testimonials {
		database.DB.Create(&testi)
		log.Printf("  ✓ Created testimonial #%d", i+1)
	}
}

func seedPermits() {
	log.Println("📄 Seeding research permits...")

	// Get users and locations
	var users []models.User
	var locations []models.ResearchLocation
	database.DB.Find(&users)
	database.DB.Find(&locations)

	if len(users) == 0 || len(locations) == 0 {
		log.Println("  ⚠ No users or locations found, skipping permits")
		return
	}

	// Find researcher user
	var researcher models.User
	for _, u := range users {
		if u.Role == "researcher" {
			researcher = u
			break
		}
	}
	if researcher.ID == 0 {
		researcher = users[0]
	}

	permits := []models.ResearchPermit{
		{
			UserID:        researcher.ID,
			LocationID:    locations[0].ID,
			Title:         "Biodiversity Assessment in Tropical Rainforest",
			Description:   "Three-month field study on endemic species distribution and population dynamics.",
			Status:        "approved",
			ReviewerNotes: "Proposal approved. Please coordinate with field coordinator Dr. Bambang for logistics.",
		},
		{
			UserID:      researcher.ID,
			LocationID:  locations[2].ID,
			Title:       "Komodo Dragon Behavioral Study",
			Description: "Observational research on feeding patterns and territorial behavior.",
			Status:      "pending",
		},
		{
			UserID:        researcher.ID,
			LocationID:    locations[1].ID,
			Title:         "Machine Learning for Climate Prediction",
			Description:   "Developing predictive models using historical climate data.",
			Status:        "rejected",
			ReviewerNotes: "Insufficient detail on data privacy measures. Please revise and resubmit.",
		},
	}

	for _, permit := range permits {
		database.DB.Create(&permit)
		log.Printf("  ✓ Created permit: %s (%s)", permit.Title, permit.Status)
	}
}
