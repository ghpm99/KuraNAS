package diary

import (
	"errors"
	"fmt"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/logger"
	"nas-go/api/pkg/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service    ServiceInterface
	logService logger.LoggerServiceInterface
}

func NewHandler(diaryService ServiceInterface, loggerService logger.LoggerServiceInterface) *Handler {
	return &Handler{
		service:    diaryService,
		logService: loggerService,
	}
}

func (handler *Handler) CreateDiaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "CreateDiary",
		Description: "Creating a new diary entry",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	var diaryDto DiaryDto

	if err := c.ShouldBindJSON(&diaryDto); err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}
	diaryDto.Name = normalizeActivityName(diaryDto.Name)
	if validationMessage := activityTextValidationMessage(diaryDto.Name, diaryDto.Description); validationMessage != "" {
		handler.logService.CompleteWithErrorLog(loggerModel, fmt.Errorf("invalid diary activity text"))
		c.JSON(http.StatusBadRequest, gin.H{"error": validationMessage})
		return
	}

	startTime := time.Now()

	diaryDto.StartTime = startTime
	diaryDto.EndTime = utils.Optional[time.Time]{HasValue: false}

	loggerModel.SetExtraData(logger.LogExtraData{
		Data: diaryDto,
	})

	diaryResult, err := handler.service.CreateDiary(diaryDto)

	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, diaryResult)
}

func (handler *Handler) DuplicateDiaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "DuplicateDiary",
		Description: "Duplicating a diary entry",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	var diaryId DiaryId

	if err := c.ShouldBindJSON(&diaryId); err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	if diaryId.ID <= 0 {
		handler.logService.CompleteWithErrorLog(loggerModel, fmt.Errorf("invalid diary id"))
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	loggerModel.SetExtraData(logger.LogExtraData{
		Data: diaryId,
	})
	diaryDto, err := handler.service.DuplicateDiary(diaryId.ID)

	if errors.Is(err, ErrDiaryNotFound) {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_DIARY_NOT_FOUND")})
		return
	}

	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, diaryDto)
}

func (handler *Handler) GetDiaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "GetDiary",
		Description: "Fetching diary entries with filter",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	page, pageSize, isPaginationValid := utils.ParsePagination(c, 100)
	if !isPaginationValid {
		return
	}

	filter, filterValidationMessage := parseDiaryListFilter(c)
	if filterValidationMessage != "" {
		handler.logService.CompleteWithErrorLog(loggerModel, fmt.Errorf("invalid diary list filter"))
		c.JSON(http.StatusBadRequest, gin.H{"error": filterValidationMessage})
		return
	}

	loggerModel.SetExtraData(logger.LogExtraData{
		Data: filter,
	})
	pagination, err := handler.service.GetDiary(filter, page, pageSize)

	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, pagination)
}

type activityEditionRequest struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	StartTime   *time.Time `json:"start_time"`
	EndedAt     *time.Time `json:"ended_at"`
}

func (handler *Handler) UpdateDiaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "UpdateDiary",
		Description: "Updating a diary entry",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	activityID, err := strconv.Atoi(c.Param("id"))
	if err != nil || activityID <= 0 {
		handler.logService.CompleteWithErrorLog(loggerModel, fmt.Errorf("invalid diary id"))
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	var updatedActivity DiaryDto
	if c.ContentType() == gin.MIMEJSON {
		updatedActivity, err = handler.editActivityFromJSON(c, activityID)
	} else {
		updatedActivity, err = handler.renameActivityFromForm(c, activityID)
	}

	var requestError *diaryRequestError
	if errors.As(err, &requestError) {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": requestError.message})
		return
	}
	if errors.Is(err, ErrDiaryNotFound) {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_DIARY_NOT_FOUND")})
		return
	}
	var overlapError *ActivityOverlapError
	if errors.As(err, &overlapError) {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusConflict, gin.H{"error": activityOverlapMessage(overlapError.ConflictingActivity)})
		return
	}
	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	loggerModel.SetExtraData(logger.LogExtraData{
		Data: updatedActivity,
	})
	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, updatedActivity)
}

type diaryRequestError struct {
	message string
}

func (requestError *diaryRequestError) Error() string {
	return requestError.message
}

func (handler *Handler) editActivityFromJSON(c *gin.Context, activityID int) (DiaryDto, error) {
	var request activityEditionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		return DiaryDto{}, &diaryRequestError{message: i18n.GetMessage("ERROR_INVALID_REQUEST")}
	}
	if request.StartTime == nil || request.StartTime.IsZero() {
		return DiaryDto{}, &diaryRequestError{message: i18n.GetMessage("ERROR_INVALID_REQUEST")}
	}

	activityName := normalizeActivityName(request.Name)
	if message := activityTextValidationMessage(activityName, request.Description); message != "" {
		return DiaryDto{}, &diaryRequestError{message: message}
	}
	if message := activityPeriodValidationMessage(*request.StartTime, request.EndedAt); message != "" {
		return DiaryDto{}, &diaryRequestError{message: message}
	}

	return handler.service.EditActivity(activityID, ActivityEdition{
		Name:        activityName,
		Description: request.Description,
		StartTime:   *request.StartTime,
		EndedAt:     request.EndedAt,
	})
}

func (handler *Handler) renameActivityFromForm(c *gin.Context, activityID int) (DiaryDto, error) {
	activityName := normalizeActivityName(c.PostForm("data"))
	if message := activityNameValidationMessage(activityName); message != "" {
		return DiaryDto{}, &diaryRequestError{message: message}
	}

	return handler.service.RenameActivity(activityID, activityName)
}

func (handler *Handler) GetSummaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "GetSummary",
		Description: "Fetching diary summary",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	day, isValidDay := parseSummaryDay(c.Query("date"))
	if !isValidDay {
		handler.logService.CompleteWithErrorLog(loggerModel, errors.New("invalid summary date"))
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_DIARY_INVALID_DATE")})
		return
	}

	summary, err := handler.service.GetSummary(day)
	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, summary)
}

func (handler *Handler) StopDiaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "StopDiary",
		Description: "Stopping the running diary activity",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	stoppedActivity, err := handler.service.StopRunningActivity()
	if errors.Is(err, ErrNoRunningActivity) {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusConflict, gin.H{"error": i18n.GetMessage("ERROR_DIARY_NO_RUNNING_ACTIVITY")})
		return
	}
	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, stoppedActivity)
}

func (handler *Handler) DeleteDiaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "DeleteDiary",
		Description: "Deleting a diary activity",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	activityID, err := strconv.Atoi(c.Param("id"))
	if err != nil || activityID <= 0 {
		handler.logService.CompleteWithErrorLog(loggerModel, fmt.Errorf("invalid diary id"))
		c.JSON(http.StatusBadRequest, gin.H{"error": i18n.GetMessage("ERROR_INVALID_REQUEST")})
		return
	}

	err = handler.service.DeleteActivity(activityID)
	if errors.Is(err, ErrDiaryNotFound) {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_DIARY_NOT_FOUND")})
		return
	}
	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.Status(http.StatusNoContent)
}

func (handler *Handler) GetRecentActivityNamesHandler(c *gin.Context) {
	activityNames, err := handler.service.GetRecentActivityNames(c.Query("q"))
	if err != nil {
		applog.ErrorWithStack("diary: recent activity names failed", err, "ip", c.ClientIP())
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}
	c.JSON(http.StatusOK, activityNames)
}
