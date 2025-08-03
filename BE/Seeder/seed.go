package main

import (
	"fmt"
	"time"
	"wan-api-kol-event/Initializers"
	"wan-api-kol-event/Models"
)

func init() {
	Initializers.LoadEnvironmentVariables()
	Initializers.ConnectToDB()
}

func main() {
	for i := 1; i <= 20; i++ {
		kol := Models.KOL{
			UserProfileID:        int64(i),
			Language:             "Vietnamese",
			Education:            fmt.Sprintf("Bachelor's Degree %d", i),
			ExpectedSalary:       int64(1000000 + i*50000),
			ExpectedSalaryEnable: true,
			ChannelSettingTypeID: int64(i % 3), // giả sử 3 loại
			IDFrontURL:           fmt.Sprintf("https://example.com/id-front-%d.jpg", i),
			IDBackURL:            fmt.Sprintf("https://example.com/id-back-%d.jpg", i),
			PortraitURL:          fmt.Sprintf("https://example.com/portrait-%d.jpg", i),
			RewardID:             int64(i),
			PaymentMethodID:      int64(i),
			TestimonialsID:       int64(i),
			VerificationStatus:   "Verified",
			Enabled:              true,
			ActiveDate:           time.Now(),
			Active:               true,
			CreatedBy:            "Seeder",
			CreatedDate:          time.Now(),
			ModifiedBy:           "Seeder",
			ModifiedDate:         time.Now(),
			IsRemove:             false,
			IsOnBoarding:         i%2 == 0,
			Code:                 fmt.Sprintf("KOL%04d", i),
			PortraitRightURL:     fmt.Sprintf("https://example.com/portrait-right-%d.jpg", i),
			PortraitLeftURL:      fmt.Sprintf("https://example.com/portrait-left-%d.jpg", i),
			LivenessStatus:       "Passed",
		}

		result := Initializers.DB.Create(&kol)
		if result.Error != nil {
			fmt.Printf("Failed to create KOL %d: %v\n", i, result.Error)
		}
	}

	fmt.Println("✅ Seeded 20 KOLs successfully")
}
