// mysql_to_pg_etl_full.go
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/stdlib"
)

const defaultBatch = 2000

type LegacyRowFull struct {
	ID                      int64
	DateOfCollection        sql.NullTime
	RequestedBy             sql.NullString
	RequesterContact        sql.NullString
	SampleReceivedOn        sql.NullTime
	SampleReceivedAt        sql.NullString
	SampleType              sql.NullString
	SentinelSite            sql.NullString
	SentinelSiteOther       sql.NullString
	PatientIDLegacy         sql.NullInt64
	CaseID                  sql.NullString
	SerialNumberBatch       sql.NullString
	CaseName                sql.NullString
	PassportNumber          sql.NullString
	EACPassID               sql.NullString
	EACDriverID             sql.NullString
	EmailAddress            sql.NullString
	AgeYears                sql.NullInt64
	DateOfBirth             sql.NullTime
	Sex                     sql.NullString
	CaseContact             sql.NullString
	HasSymptoms             sql.NullString
	DateOfSymptoms          sql.NullTime
	Village                 sql.NullString
	Subcounty               sql.NullString
	PatientDistrict         sql.NullString
	District                sql.NullString
	HasHistoryOfTravel      sql.NullString
	CountriesOfTravel       sql.NullString
	Nationality             sql.NullString
	SpecimenULIN            sql.NullString
	ULIN                    sql.NullString
	TestDate                sql.NullTime
	DateOfArrival           sql.NullTime
	Result                  sql.NullString
	RDT_IgM_Result          sql.NullString
	RDT_IgG_Result          sql.NullString
	AdditionalTravelComment sql.NullString
	OriginalFileName        sql.NullString
	TypeOfSite              sql.NullString
	RefLab                  sql.NullString
	RefLabName              sql.NullString
	ApprovedBy              sql.NullString
	ApproverSignature       sql.NullString
	UsedFileName            sql.NullString
	WhoIsBeingTested        sql.NullString
	ReceiptNumber           sql.NullString
	IsReleasedInt           sql.NullInt64
	ShowResult              sql.NullString
	IsPrinted               sql.NullString
	CreatedAt               sql.NullTime
	UpdatedAt               sql.NullTime
	UploadedBy              sql.NullInt64
	OldResult               sql.NullString
	ResultChangeDate        sql.NullTime
	ResultChangeComments    sql.NullString
	DownloadCounter         sql.NullInt64
	PrintedBy               sql.NullString
	EmailSent               sql.NullString
	EACResultSent           sql.NullString
	IsClassified            sql.NullString
	CtValue                 sql.NullString
	PlatformRange           sql.NullString
	TestingPlatform         sql.NullString
	TestedBy                sql.NullString
	LastUpdatedBy           sql.NullString
	DeletedBy               sql.NullString
	DeletedOn               sql.NullTime
	LastPrintedOn           sql.NullTime
	TestMethod              sql.NullString
	EverTestedPositive      sql.NullString
	IsVaccinated            sql.NullString
	VaccineType             sql.NullString
	DosesReceived           sql.NullString
	LastVaccinationDate     sql.NullTime
	ReviewedBy              sql.NullString
	ReviewedAt              sql.NullTime
	AuthorizedBy            sql.NullString
	AuthorizedAt            sql.NullTime
}

var patientUpsert = `
INSERT INTO patients
(first_name, last_name, other_names, dob, age, gender, patient_number, address, phone, email, requesting_clinician, other_details, created_by, created_at, updated_at, status)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
ON CONFLICT (patient_number) DO UPDATE
  SET first_name = COALESCE(EXCLUDED.first_name, patients.first_name),
      last_name = COALESCE(EXCLUDED.last_name, patients.last_name),
      other_names = COALESCE(patients.other_names, EXCLUDED.other_names),
      dob = COALESCE(EXCLUDED.dob, patients.dob),
      age = COALESCE(EXCLUDED.age, patients.age),
      gender = COALESCE(EXCLUDED.gender, patients.gender),
      address = COALESCE(EXCLUDED.address, patients.address),
      phone = COALESCE(EXCLUDED.phone, patients.phone),
      email = COALESCE(EXCLUDED.email, patients.email),
      requesting_clinician = COALESCE(EXCLUDED.requesting_clinician, patients.requesting_clinician),
      other_details = patients.other_details || EXCLUDED.other_details,
      updated_at = EXCLUDED.updated_at
RETURNING id;
`

var sampleInsert = `
INSERT INTO samples
(patient_id, sample_type, sample_identifier, collection_date, collection_time,
 collected_by, received_date, received_time, received_by, test_type, test_date, tested_by,
 other_details, created_by, created_at, status)
VALUES
($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
RETURNING id;
`

func main() {
	mysqlDSN := os.Getenv("MYSQL_DSN")
	pgDSN := os.Getenv("PG_DSN")
	if mysqlDSN == "" || pgDSN == "" {
		log.Fatal("MYSQL_DSN and PG_DSN environment variables are required")
	}

	batchSize := defaultBatch
	if bs := os.Getenv("BATCH_SIZE"); bs != "" {
		if v, err := strconv.Atoi(bs); err == nil && v > 0 {
			batchSize = v
		}
	}

	// open mysql
	mysqlDB, err := sql.Open("mysql", mysqlDSN)
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer mysqlDB.Close()

	// open pg
	pgConnConfig, err := stdlib.ParseConfig(pgDSN)
	if err != nil {
		log.Fatalf("parse pg dsn: %v", err)
	}
	pgDriverName := "pg_driver_full"
	stdlib.RegisterConnConfig(pgDriverName, pgConnConfig)
	pgDB, err := sql.Open(pgDriverName, pgDSN)
	if err != nil {
		log.Fatalf("open pg: %v", err)
	}
	defer pgDB.Close()

	ctx := context.Background()
	if err := mysqlDB.Ping(); err != nil {
		log.Fatalf("mysql ping: %v", err)
	}
	if err := pgDB.Ping(); err != nil {
		log.Fatalf("pg ping: %v", err)
	}

	log.Printf("Starting full-field migration (batch=%d)...", batchSize)

	lastID := int64(0)
	totalRows := 0

	selectQuery := `
SELECT
 id, date_of_collection, requested_by, requester_contact, sample_received_on, sample_received_at,
 sample_type, sentinel_site, sentinel_site_other, patient_id, case_id, serial_number_batch, case_name,
 passport_number, eacpass_id, eac_driver_id, email_address, age_years, date_of_birth, sex, case_contact,
 has_symptoms, date_of_symptoms, village, subcounty, patient_district, district, has_history_of_travel,
 countries_of_travel, nationality, specimen_ulin, ulin, test_date, date_of_arrival, result,
 rdt_igm_result, rdt_igg_result, additional_travel_comments, original_file_name, type_of_site,
 ref_lab, ref_lab_name, approved_by, approver_signature, used_file_name, who_is_being_tested,
 receipt_number, is_released, show_result, is_printed, created_at, updated_at, uploaded_by,
 old_result, result_change_date, result_change_comments, download_counter, printed_by, email_sent,
 eac_result_sent, is_classified, ct_value, platform_range, testing_platform, tested_by, last_updated_by,
 deleted_by, deleted_on, last_printed_on, test_method, ever_tested_positive, is_vaccinated, vaccine_type,
 doses_received, last_vaccination_date, reviewed_by, reviewed_at, authorized_by, authorized_at
FROM legacy_table
WHERE id > ?
ORDER BY id
LIMIT ?
`

	for {
		rows, err := mysqlDB.Query(selectQuery, lastID, batchSize)
		if err != nil {
			log.Fatalf("query batch: %v", err)
		}
		batchCount := 0

		tx, err := pgDB.BeginTx(ctx, &sql.TxOptions{})
		if err != nil {
			rows.Close()
			log.Fatalf("begin tx: %v", err)
		}

		for rows.Next() {
			var r LegacyRowFull
			// Scan in the same order as the SELECT
			err = rows.Scan(
				&r.ID, &r.DateOfCollection, &r.RequestedBy, &r.RequesterContact, &r.SampleReceivedOn, &r.SampleReceivedAt,
				&r.SampleType, &r.SentinelSite, &r.SentinelSiteOther, &r.PatientIDLegacy, &r.CaseID, &r.SerialNumberBatch, &r.CaseName,
				&r.PassportNumber, &r.EACPassID, &r.EACDriverID, &r.EmailAddress, &r.AgeYears, &r.DateOfBirth, &r.Sex, &r.CaseContact,
				&r.HasSymptoms, &r.DateOfSymptoms, &r.Village, &r.Subcounty, &r.PatientDistrict, &r.District, &r.HasHistoryOfTravel,
				&r.CountriesOfTravel, &r.Nationality, &r.SpecimenULIN, &r.ULIN, &r.TestDate, &r.DateOfArrival, &r.Result,
				&r.RDT_IgM_Result, &r.RDT_IgG_Result, &r.AdditionalTravelComment, &r.OriginalFileName, &r.TypeOfSite,
				&r.RefLab, &r.RefLabName, &r.ApprovedBy, &r.ApproverSignature, &r.UsedFileName, &r.WhoIsBeingTested,
				&r.ReceiptNumber, &r.IsReleasedInt, &r.ShowResult, &r.IsPrinted, &r.CreatedAt, &r.UpdatedAt, &r.UploadedBy,
				&r.OldResult, &r.ResultChangeDate, &r.ResultChangeComments, &r.DownloadCounter, &r.PrintedBy, &r.EmailSent,
				&r.EACResultSent, &r.IsClassified, &r.CtValue, &r.PlatformRange, &r.TestingPlatform, &r.TestedBy, &r.LastUpdatedBy,
				&r.DeletedBy, &r.DeletedOn, &r.LastPrintedOn, &r.TestMethod, &r.EverTestedPositive, &r.IsVaccinated, &r.VaccineType,
				&r.DosesReceived, &r.LastVaccinationDate, &r.ReviewedBy, &r.ReviewedAt, &r.AuthorizedBy, &r.AuthorizedAt,
			)
			if err != nil {
				rows.Close()
				_ = tx.Rollback()
				log.Fatalf("scan row: %v", err)
			}

			// Build patient values
			patientNumber := strings.TrimSpace(nullStringToString(r.CaseID))
			if patientNumber == "" {
				patientNumber = fmt.Sprintf("legacy-%d", r.ID)
			}

			firstName, lastName, otherNames := splitName(nullStringToString(r.CaseName))
			address := joinNonEmpty(", ",
				nullStringToString(r.Village),
				nullStringToString(r.Subcounty),
				nullStringToString(r.PatientDistrict),
				nullStringToString(r.District),
			)

			var dobVal interface{}
			if r.DateOfBirth.Valid {
				dobVal = r.DateOfBirth.Time
			} else {
				dobVal = nil
			}
			var ageVal interface{}
			if r.AgeYears.Valid {
				ageVal = r.AgeYears.Int64
			}

			createdAt := time.Now()
			updatedAt := createdAt
			if r.CreatedAt.Valid {
				createdAt = r.CreatedAt.Time
			}
			if r.UpdatedAt.Valid {
				updatedAt = r.UpdatedAt.Time
			}

			// patient other details: include many legacy fields for reconciliation
			patientOther := map[string]interface{}{
				"legacy_patient_id":      nullInt64OrNil(r.PatientIDLegacy),
				"serial_number_batch":    nullStringOrNil(r.SerialNumberBatch),
				"passport_number":        nullStringOrNil(r.PassportNumber),
				"eacpass_id":             nullStringOrNil(r.EACPassID),
				"eac_driver_id":          nullStringOrNil(r.EACDriverID),
				"has_symptoms":           nullStringOrNil(r.HasSymptoms),
				"date_of_symptoms":       nullTimeOrNil(r.DateOfSymptoms),
				"has_history_of_travel":  nullStringOrNil(r.HasHistoryOfTravel),
				"countries_of_travel":    nullStringOrNil(r.CountriesOfTravel),
				"nationality":            nullStringOrNil(r.Nationality),
				"original_file_name":     nullStringOrNil(r.OriginalFileName),
				"type_of_site":           nullStringOrNil(r.TypeOfSite),
				"ref_lab":                nullStringOrNil(r.RefLab),
				"ref_lab_name":           nullStringOrNil(r.RefLabName),
				"approved_by":            nullStringOrNil(r.ApprovedBy),
				"approver_signature":     nullStringOrNil(r.ApproverSignature),
				"who_is_being_tested":    nullStringOrNil(r.WhoIsBeingTested),
				"receipt_number":         nullStringOrNil(r.ReceiptNumber),
				"old_result":             nullStringOrNil(r.OldResult),
				"result_change_date":     nullTimeOrNil(r.ResultChangeDate),
				"result_change_comments": nullStringOrNil(r.ResultChangeComments),
				"download_counter":       nullInt64OrNil(r.DownloadCounter),
				"printed_by":             nullStringOrNil(r.PrintedBy),
				"email_sent":             nullStringOrNil(r.EmailSent),
				"eac_result_sent":        nullStringOrNil(r.EACResultSent),
				"is_classified":          nullStringOrNil(r.IsClassified),
				"platform_range":         nullStringOrNil(r.PlatformRange),
				"last_updated_by":        nullStringOrNil(r.LastUpdatedBy),
				"deleted_by":             nullStringOrNil(r.DeletedBy),
				"deleted_on":             nullTimeOrNil(r.DeletedOn),
				"last_printed_on":        nullTimeOrNil(r.LastPrintedOn),
				"ever_tested_positive":   nullStringOrNil(r.EverTestedPositive),
				"is_vaccinated":          nullStringOrNil(r.IsVaccinated),
				"vaccine_type":           nullStringOrNil(r.VaccineType),
				"doses_received":         nullStringOrNil(r.DosesReceived),
				"last_vaccination_date":  nullTimeOrNil(r.LastVaccinationDate),
				"reviewed_by":            nullStringOrNil(r.ReviewedBy),
				"reviewed_at":            nullTimeOrNil(r.ReviewedAt),
				"authorized_by":          nullStringOrNil(r.AuthorizedBy),
				"authorized_at":          nullTimeOrNil(r.AuthorizedAt),
				"uploaded_by":            nullInt64OrNil(r.UploadedBy),
				"requester_contact":      nullStringOrNil(r.RequesterContact),
			}
			patientOtherJSON, _ := json.Marshal(patientOther)

			createdByVal := interface{}(nil)
			if r.UploadedBy.Valid {
				createdByVal = r.UploadedBy.Int64
			}

			// Upsert patient and get id
			var patientID int64
			err = tx.QueryRowContext(ctx, patientUpsert,
				firstName,
				lastName,
				otherNames,
				dobVal,
				ageVal,
				nullOrNil(nullStringToString(r.Sex)),
				patientNumber,
				nullOrNil(address),
				nullOrNil(nullStringToString(r.CaseContact)),
				nullOrNil(nullStringToString(r.EmailAddress)),
				nullOrNil(nullStringToString(r.RequestedBy)),
				patientOtherJSON,
				createdByVal,
				createdAt,
				updatedAt,
				"active",
			).Scan(&patientID)
			if err != nil {
				rows.Close()
				_ = tx.Rollback()
				log.Fatalf("upsert patient: %v", err)
			}

			// Build sample values
			sampleIdentifier := strings.TrimSpace(nullStringToString(r.SpecimenULIN))
			if sampleIdentifier == "" {
				sampleIdentifier = strings.TrimSpace(nullStringToString(r.ULIN))
			}
			var collectionDate interface{}
			if r.DateOfCollection.Valid {
				collectionDate = r.DateOfCollection.Time
			}
			var receivedDate interface{}
			if r.SampleReceivedOn.Valid {
				receivedDate = r.SampleReceivedOn.Time
			}
			var receivedTime interface{}
			if r.SampleReceivedAt.Valid {
				receivedTime = r.SampleReceivedAt.String
			}
			var testDate interface{}
			if r.TestDate.Valid {
				testDate = r.TestDate.Time
			}

			// sample other details: capture results, RDT fields, platform etc
			sampleOther := map[string]interface{}{
				"result":                     nullStringOrNil(r.Result),
				"rdt_igm_result":             nullStringOrNil(r.RDT_IgM_Result),
				"rdt_igg_result":             nullStringOrNil(r.RDT_IgG_Result),
				"additional_travel_comments": nullStringOrNil(r.AdditionalTravelComment),
				"original_file_name":         nullStringOrNil(r.OriginalFileName),
				"ref_lab":                    nullStringOrNil(r.RefLab),
				"ref_lab_name":               nullStringOrNil(r.RefLabName),
				"is_released":                nullInt64OrNil(r.IsReleasedInt),
				"show_result":                nullStringOrNil(r.ShowResult),
				"is_printed":                 nullStringOrNil(r.IsPrinted),
				"old_result":                 nullStringOrNil(r.OldResult),
				"result_change_date":         nullTimeOrNil(r.ResultChangeDate),
				"result_change_comments":     nullStringOrNil(r.ResultChangeComments),
				"download_counter":           nullInt64OrNil(r.DownloadCounter),
				"printed_by":                 nullStringOrNil(r.PrintedBy),
				"email_sent":                 nullStringOrNil(r.EmailSent),
				"eac_result_sent":            nullStringOrNil(r.EACResultSent),
				"is_classified":              nullStringOrNil(r.IsClassified),
				"ct_value":                   nullStringOrNil(r.CtValue),
				"platform_range":             nullStringOrNil(r.PlatformRange),
				"testing_platform":           nullStringOrNil(r.TestingPlatform),
				"last_updated_by":            nullStringOrNil(r.LastUpdatedBy),
				"deleted_by":                 nullStringOrNil(r.DeletedBy),
				"deleted_on":                 nullTimeOrNil(r.DeletedOn),
				"last_printed_on":            nullTimeOrNil(r.LastPrintedOn),
				"test_method":                nullStringOrNil(r.TestMethod),
				"ever_tested_positive":       nullStringOrNil(r.EverTestedPositive),
				"is_vaccinated":              nullStringOrNil(r.IsVaccinated),
				"vaccine_type":               nullStringOrNil(r.VaccineType),
				"doses_received":             nullStringOrNil(r.DosesReceived),
				"last_vaccination_date":      nullTimeOrNil(r.LastVaccinationDate),
				"reviewed_by":                nullStringOrNil(r.ReviewedBy),
				"reviewed_at":                nullTimeOrNil(r.ReviewedAt),
				"authorized_by":              nullStringOrNil(r.AuthorizedBy),
				"authorized_at":              nullTimeOrNil(r.AuthorizedAt),
				"receipt_number":             nullStringOrNil(r.ReceiptNumber),
				"serial_number_batch":        nullStringOrNil(r.SerialNumberBatch),
				"eacpass_id":                 nullStringOrNil(r.EACPassID),
				"eac_driver_id":              nullStringOrNil(r.EACDriverID),
			}
			sampleOtherJSON, _ := json.Marshal(sampleOther)

			status := "pending"
			if r.IsReleasedInt.Valid && r.IsReleasedInt.Int64 != 0 {
				status = "released"
			}

			// insert sample
			var sampleID int64
			err = tx.QueryRowContext(ctx, sampleInsert,
				patientID,
				nullOrNil(nullStringToString(r.SampleType)),
				nullOrNil(sampleIdentifier),
				collectionDate,
				receivedTime,
				nullOrNil(nullStringToString(r.RequestedBy)),
				receivedDate,
				receivedTime,
				nullOrNil(nullStringToString(r.RequestedBy)),
				nullOrNil(nullStringToString(r.TestingPlatform)),
				testDate,
				nullOrNil(nullStringToString(r.TestedBy)),
				sampleOtherJSON,
				createdByVal(createdByValFromRow(r.UploadedBy)),
				createdAt,
				status,
			).Scan(&sampleID)
			if err != nil {
				rows.Close()
				_ = tx.Rollback()
				log.Fatalf("insert sample: %v", err)
			}

			lastID = r.ID
			batchCount++
			totalRows++
			if totalRows%100 == 0 {
				log.Printf("processed %d rows (last legacy id=%d)", totalRows, lastID)
			}
		}

		rows.Close()
		if err := rows.Err(); err != nil {
			_ = tx.Rollback()
			log.Fatalf("rows err: %v", err)
		}

		if err := tx.Commit(); err != nil {
			log.Fatalf("tx commit: %v", err)
		}

		if batchCount == 0 {
			break
		}
	}

	log.Printf("Migration finished. Total legacy rows processed: %d", totalRows)
}

// helpers

func nullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
func nullStringOrNil(ns sql.NullString) interface{} {
	if ns.Valid {
		return ns.String
	}
	return nil
}
func nullInt64OrNil(ni sql.NullInt64) interface{} {
	if ni.Valid {
		return ni.Int64
	}
	return nil
}
func nullTimeOrNil(nt sql.NullTime) interface{} {
	if nt.Valid {
		return nt.Time
	}
	return nil
}
func nullOrNil(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
func createdByValFromRow(n sql.NullInt64) interface{} {
	if n.Valid {
		return n.Int64
	}
	return nil
}

func joinNonEmpty(sep string, parts ...string) string {
	out := []string{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && p != "<nil>" {
			out = append(out, p)
		}
	}
	return strings.Join(out, sep)
}

func splitName(full string) (first, last, other string) {
	full = strings.TrimSpace(full)
	if full == "" {
		return "", "", ""
	}
	parts := strings.Fields(full)
	if len(parts) == 0 {
		return "", "", ""
	}
	first = parts[0]
	if len(parts) == 1 {
		return first, "", ""
	}
	last = parts[1]
	if len(parts) > 2 {
		other = strings.Join(parts[2:], " ")
	}
	return
}
