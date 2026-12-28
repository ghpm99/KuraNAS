package migrations

import (
	"database/sql"
	_ "embed"
	"time"

	"github.com/lib/pq"

	"nas-go/api/pkg/capturedate"
)

//go:embed queries/0096_select_image_dates.sql
var selectImageDatesQuery string

//go:embed queries/0096_update_image_taken_at.sql
var updateImageTakenAtQuery string

type fileNameDates struct {
	fileIDs []int64
	dates   []string
}

// BackfillImageTakenAtFromFileName moves already indexed images without a valid
// EXIF date to the date written in their file name.
func BackfillImageTakenAtFromFileName(tx *sql.Tx) error {
	datesFromNames, err := readFileNameDates(tx, time.Now())
	if err != nil {
		return err
	}
	_, err = tx.Exec(updateImageTakenAtQuery, pq.Array(datesFromNames.fileIDs), pq.Array(datesFromNames.dates))
	return err
}

func readFileNameDates(tx *sql.Tx, now time.Time) (fileNameDates, error) {
	rows, err := tx.Query(selectImageDatesQuery)
	if err != nil {
		return fileNameDates{}, err
	}
	defer rows.Close()

	datesFromNames := fileNameDates{fileIDs: []int64{}, dates: []string{}}
	for rows.Next() {
		var fileID int64
		var fileName, dateTimeOriginal, dateTime string
		if err := rows.Scan(&fileID, &fileName, &dateTimeOriginal, &dateTime); err != nil {
			return fileNameDates{}, err
		}
		if _, hasExifDate := capturedate.FirstValidExif(dateTimeOriginal, dateTime); hasExifDate {
			continue
		}
		if fileNameDate, isValid := capturedate.ParseFileName(fileName, now); isValid {
			datesFromNames.fileIDs = append(datesFromNames.fileIDs, fileID)
			datesFromNames.dates = append(datesFromNames.dates, fileNameDate.Format(time.RFC3339))
		}
	}
	return datesFromNames, rows.Err()
}
