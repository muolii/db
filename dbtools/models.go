package dbtools

type Suggestion struct {
	IDSuggestion     int    `gorm:"column:idSuggestion;primaryKey"`
	IDSuggestionType int    `gorm:"column:idSuggestionType"`
	IDUniqueID       int    `gorm:"column:idUniqueID"`
	IDProfile        int    `gorm:"column:idProfile"`
	Suggestion       string `gorm:"column:suggestion"`
	Active           bool   `gorm:"column:active"`
	Confidence       int    `gorm:"column:confidence"`
	LastUpdated      string `gorm:"column:last_updated"`
}

type Interaction struct {
	IDInteraction     int    `gorm:"column:idInteraction;primaryKey"`
	IDSession         int    `gorm:"column:idSession"`
	IDInteractionType int    `gorm:"column:idInteractionType"`
	Timestamp         string `gorm:"column:timestamp"`
}

type Edit struct {
	IDEdit        int    `gorm:"column:idEdit;primaryKey"`
	IDInteraction int    `gorm:"column:IdInteraction"`
	IDEntryType   int    `gorm:"column:idEntryType"`
	Mode          string `gorm:"column:mode"`
	IsCorrect     int    `gorm:"column:isCorrect"`
}

type Edit_DelRow struct {
	IDEdit     int    `gorm:"column:idEdit"`
	IDUniqueID int    `gorm:"column:idUniqueID"`
	Comment    string `gorm:"column:comment"`
}

type Edit_NewRow struct {
	IDEdit       int `gorm:"column:idEdit"`
	IDSuggestion int `gorm:"column:idSuggestion"`
	IsCorrect    int `gorm:"column:isCorrect"`
}

type Edit_Suggestion struct {
	IDEdit           int  `gorm:"column:idEdit"`
	IDSuggestion     int  `gorm:"column:idSuggestion"`
	IsPrevSuggestion bool `gorm:"column:isPrevSuggestion"`
	IsNew            int  `gorm:"column:isNew"`
	IsChosen         bool `gorm:"column:isChosen"`
}
