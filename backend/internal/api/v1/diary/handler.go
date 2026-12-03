package diary

import (
	"errors"
	"fmt"
	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/logger"
	"nas-go/api/pkg/utils"
	"net/http"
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

	filter := DiaryFilter{}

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

func (handler *Handler) UpdateDiaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "UpdateDiary",
		Description: "Updating a diary entry",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	activityName := normalizeActivityName(c.PostForm("data"))
	if validationMessage := activityNameValidationMessage(activityName); validationMessage != "" {
		handler.logService.CompleteWithErrorLog(loggerModel, fmt.Errorf("invalid diary activity name"))
		c.JSON(http.StatusBadRequest, gin.H{"error": validationMessage})
		return
	}

	diaryDto := DiaryDto{
		Name: activityName,
	}

	loggerModel.SetExtraData(logger.LogExtraData{
		Data: diaryDto,
	})

	updated, err := handler.service.UpdateDiary(diaryDto)
	if err != nil {
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": i18n.GetMessage("ERROR_INTERNAL")})
		return
	}
	if !updated {
		err := fmt.Errorf("%s", i18n.GetMessage("ERROR_DIARY_NOT_FOUND"))
		handler.logService.CompleteWithErrorLog(loggerModel, err)
		c.JSON(http.StatusNotFound, gin.H{"error": i18n.GetMessage("ERROR_DIARY_NOT_FOUND")})
		return
	}

	handler.logService.CompleteWithSuccessLog(loggerModel)
	c.JSON(http.StatusOK, diaryDto)
}

func (handler *Handler) GetSummaryHandler(c *gin.Context) {

	loggerModel, _ := handler.logService.CreateLog(logger.LoggerModel{
		Name:        "GetSummary",
		Description: "Fetching diary summary",
		Level:       logger.LogLevelInfo,
		Status:      logger.LogStatusPending,
		IPAddress:   c.ClientIP(),
	}, nil)

	summary, err := handler.service.GetSummary()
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
