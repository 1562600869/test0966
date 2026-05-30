package main

import (
	"encoding/json"
	"os"
	"time"
)

type HiveType string

const (
	HiveTypeItalian HiveType = "意蜂"
	HiveTypeChinese HiveType = "中蜂"
	HiveTypeBlack   HiveType = "欧黑蜂"
)

var validHiveTypes = map[HiveType]bool{
	HiveTypeItalian: true,
	HiveTypeChinese: true,
	HiveTypeBlack:   true,
}

func IsValidHiveType(t HiveType) bool {
	return validHiveTypes[t]
}

type QueenStatus string

const (
	QueenStatusActive   QueenStatus = "活跃"
	QueenStatusNotFound QueenStatus = "未见"
	QueenStatusSuspect  QueenStatus = "疑似更替"
)

var validQueenStatuses = map[QueenStatus]bool{
	QueenStatusActive:   true,
	QueenStatusNotFound: true,
	QueenStatusSuspect:  true,
}

func IsValidQueenStatus(q QueenStatus) bool {
	return validQueenStatuses[q]
}

type Population string

const (
	PopulationStrong Population = "旺盛"
	PopulationNormal Population = "正常"
	PopulationWeak   Population = "偏弱"
)

var validPopulations = map[Population]bool{
	PopulationStrong: true,
	PopulationNormal: true,
	PopulationWeak:   true,
}

func IsValidPopulation(p Population) bool {
	return validPopulations[p]
}

type Disease string

const (
	DiseaseNone    Disease = "无"
	DiseaseChalk   Disease = "白垩病"
	DiseaseAmerican Disease = "美洲腐臭病"
	DiseaseOther   Disease = "其他"
)

var validDiseases = map[Disease]bool{
	DiseaseNone:     true,
	DiseaseChalk:    true,
	DiseaseAmerican: true,
	DiseaseOther:    true,
}

func IsValidDisease(d Disease) bool {
	return validDiseases[d]
}

type Hive struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Type        HiveType  `json:"type"`
	InstallDate time.Time `json:"install_date"`
}

type Inspection struct {
	ID          int         `json:"id"`
	HiveID      int         `json:"hive_id"`
	Date        time.Time   `json:"date"`
	QueenStatus QueenStatus `json:"queen_status"`
	Population  Population  `json:"population"`
	Disease     Disease     `json:"disease"`
}

type Harvest struct {
	ID      int       `json:"id"`
	HiveID  int       `json:"hive_id"`
	Date    time.Time `json:"date"`
	HoneyKg float64   `json:"honey_kg"`
	WaxKg   float64   `json:"wax_kg"`
}

type DataStore struct {
	Hives       []Hive       `json:"hives"`
	Inspections []Inspection `json:"inspections"`
	Harvests    []Harvest    `json:"harvests"`
	NextHiveID       int `json:"next_hive_id"`
	NextInspectionID int `json:"next_inspection_id"`
	NextHarvestID    int `json:"next_harvest_id"`
}

const dataFile = "honey_data.json"

func LoadData() (*DataStore, error) {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return &DataStore{
				NextHiveID:       1,
				NextInspectionID: 1,
				NextHarvestID:    1,
			}, nil
		}
		return nil, err
	}

	var store DataStore
	err = json.Unmarshal(file, &store)
	if err != nil {
		return nil, err
	}

	if store.NextHiveID == 0 {
		store.NextHiveID = 1
	}
	if store.NextInspectionID == 0 {
		store.NextInspectionID = 1
	}
	if store.NextHarvestID == 0 {
		store.NextHarvestID = 1
	}

	return &store, nil
}

func SaveData(store *DataStore) error {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func (s *DataStore) AddHive(hive Hive) int {
	id := s.NextHiveID
	hive.ID = id
	s.NextHiveID++
	s.Hives = append(s.Hives, hive)
	return id
}

func (s *DataStore) GetHive(id int) *Hive {
	for i := range s.Hives {
		if s.Hives[i].ID == id {
			return &s.Hives[i]
		}
	}
	return nil
}

func (s *DataStore) AddInspection(inspection Inspection) {
	inspection.ID = s.NextInspectionID
	s.NextInspectionID++
	s.Inspections = append(s.Inspections, inspection)
}

func (s *DataStore) AddHarvest(harvest Harvest) {
	harvest.ID = s.NextHarvestID
	s.NextHarvestID++
	s.Harvests = append(s.Harvests, harvest)
}
