package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/filesystem"
)

const reviewArticlePageSize = 20

func internalArticleViewer(e *core.RequestEvent) bool {
	return e.Auth != nil && internalRole(e.Auth)
}

func articleVisibleToViewer(e *core.RequestEvent, article *core.Record) bool {
	return article.GetBool("published") && (article.GetString("visibility") != "internal" || internalArticleViewer(e))
}

func reviewArticleOffset(e *core.RequestEvent) (int, error) {
	raw := e.Request.URL.Query().Get("offset")
	if raw == "" {
		return 0, nil
	}
	offset, err := strconv.Atoi(raw)
	if err != nil || offset < 0 || offset%reviewArticlePageSize != 0 {
		return 0, e.BadRequestError("Invalid article offset.", nil)
	}
	return offset, nil
}

func articleHardwareIDs(article *core.Record) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, id := range append([]string{article.GetString("hardware_id")}, article.GetStringSlice("hardware_ids")...) {
		if id != "" && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

func hardwareForArticles(app core.App, articles []*core.Record) (map[string]*core.Record, error) {
	ids := map[string]bool{}
	for _, article := range articles {
		for _, id := range articleHardwareIDs(article) {
			ids[id] = true
		}
	}
	result := map[string]*core.Record{}
	if len(ids) == 0 {
		return result, nil
	}
	filters := make([]string, 0, len(ids))
	params := dbx.Params{}
	for id := range ids {
		key := "hardware" + strconv.Itoa(len(filters))
		filters = append(filters, "id = {:"+key+"}")
		params[key] = id
	}
	rows, err := app.FindRecordsByFilter("hardware", "("+strings.Join(filters, " || ")+")", "name,id", 0, 0, params)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.Id] = row
	}
	return result, nil
}

func reviewArticleData(article *core.Record, hardware map[string]*core.Record) map[string]any {
	var body any
	_ = article.UnmarshalJSONField("body", &body)
	attached := make([]map[string]any, 0)
	for _, id := range articleHardwareIDs(article) {
		if item := hardware[id]; item != nil {
			category := item.GetString("kind")
			attached = append(attached, map[string]any{"id": item.Id, "identityCode": item.GetString("identity_code"), "name": item.GetString("name"), "brand": item.GetString("brand"), "category": category})
		}
	}
	return map[string]any{
		"id": article.Id, "identityCode": article.GetString("identity_code"), "title": article.GetString("title"), "summary": article.GetString("summary"),
		"body": body, "images": article.GetStringSlice("images"), "visibility": article.GetString("visibility"),
		"hardware": attached, "created": article.GetString("created"), "updated": article.GetString("updated"),
	}
}

func reviewArticlePage(e *core.RequestEvent, offset int, hardwareID string) (map[string]any, error) {
	filter := `published = true`
	params := dbx.Params{}
	if !internalArticleViewer(e) {
		filter += ` && (visibility = "" || visibility = "public")`
	}
	if hardwareID != "" {
		filter += ` && (hardware_id = {:hardware} || hardware_ids.id = {:hardware})`
		params["hardware"] = hardwareID
	}
	rows, err := e.App.FindRecordsByFilter("hardware_articles", filter, "-created,-id", reviewArticlePageSize+1, offset, params)
	if err != nil {
		return nil, err
	}
	hasMore := len(rows) > reviewArticlePageSize
	if hasMore {
		rows = rows[:reviewArticlePageSize]
	}
	hardware, err := hardwareForArticles(e.App, rows)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, reviewArticleData(row, hardware))
	}
	return map[string]any{"items": items, "hasMore": hasMore, "nextOffset": offset + reviewArticlePageSize}, nil
}

func bindReviewArticleRoutes(e *core.ServeEvent) {
	e.Router.GET("/api/hpahub/review-articles", func(e *core.RequestEvent) error {
		noCache(e)
		offset, err := reviewArticleOffset(e)
		if err != nil {
			return err
		}
		page, err := reviewArticlePage(e, offset, "")
		if err != nil {
			return e.InternalServerError("Unable to load review articles.", err)
		}
		return e.JSON(200, page)
	})

	e.Router.GET("/api/hpahub/review-articles/{id}", func(e *core.RequestEvent) error {
		noCache(e)
		article, err := findRecordByIdentityCode(e.App, "hardware_articles", e.Request.PathValue("id"))
		if err != nil || !articleVisibleToViewer(e, article) {
			return e.NotFoundError("Not found.", nil)
		}
		hardware, err := hardwareForArticles(e.App, []*core.Record{article})
		if err != nil {
			return e.InternalServerError("Unable to load article hardware.", err)
		}
		return e.JSON(200, reviewArticleData(article, hardware))
	})

	e.Router.GET("/api/hpahub/review-articles/{id}/images/{file}", func(e *core.RequestEvent) error {
		noCache(e)
		article, err := findRecordByIdentityCode(e.App, "hardware_articles", e.Request.PathValue("id"))
		if err != nil || !articleVisibleToViewer(e, article) {
			return e.NotFoundError("Not found.", nil)
		}
		return serveContentFile(e, article, "images", e.Request.PathValue("file"))
	})

	e.Router.POST("/api/hpahub/review-articles", func(e *core.RequestEvent) error {
		noCache(e)
		owner, err := hardwareMember(e)
		if err != nil {
			return err
		}
		e.Request.Body = http.MaxBytesReader(e.Response, e.Request.Body, 100<<20)
		if err := e.Request.ParseMultipartForm(32 << 20); err != nil {
			return e.BadRequestError("Invalid article.", err)
		}
		defer e.Request.MultipartForm.RemoveAll()
		var hardwareIDs []string
		if err := json.Unmarshal([]byte(e.Request.FormValue("hardwareIds")), &hardwareIDs); err != nil || len(hardwareIDs) > 20 {
			return e.BadRequestError("Select up to 20 hardware items.", nil)
		}
		seen := map[string]bool{}
		cleanIDs := make([]string, 0, len(hardwareIDs))
		for _, id := range hardwareIDs {
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			item, findErr := e.App.FindRecordById("hardware", id)
			if findErr != nil || (!item.GetBool("is_public") && !hardwareCanManage(e, item)) {
				return e.BadRequestError("A selected hardware item is unavailable.", nil)
			}
			cleanIDs = append(cleanIDs, id)
		}
		title := strings.TrimSpace(e.Request.FormValue("title"))
		summary := strings.TrimSpace(e.Request.FormValue("summary"))
		content := e.Request.FormValue("body")
		visibility := e.Request.FormValue("visibility")
		if visibility == "" {
			visibility = "public"
		}
		if title == "" || utf8.RuneCountInString(title) > 160 || utf8.RuneCountInString(summary) > 1000 || len(content) == 0 || len(content) > 1<<20 || (visibility != "public" && visibility != "internal") {
			return e.BadRequestError("Invalid article.", nil)
		}
		if visibility == "public" {
			for _, id := range cleanIDs {
				item, _ := e.App.FindRecordById("hardware", id)
				if !item.GetBool("is_public") {
					return e.BadRequestError("Public articles can only link public hardware.", nil)
				}
			}
		}
		uploads := e.Request.MultipartForm.File["images"]
		if len(uploads) > 20 {
			return e.BadRequestError("Too many images.", nil)
		}
		collection, err := e.App.FindCollectionByNameOrId("hardware_articles")
		if err != nil {
			return e.InternalServerError("Article storage unavailable.", err)
		}
		article := core.NewRecord(collection)
		article.Set("author_user_id", owner.Id)
		article.Set("title", title)
		article.Set("summary", summary)
		article.Set("body", map[string]string{"markdown": content})
		article.Set("hardware_ids", cleanIDs)
		if len(cleanIDs) > 0 {
			article.Set("hardware_id", cleanIDs[0])
		}
		article.Set("visibility", visibility)
		article.Set("published", true)
		for _, header := range uploads {
			file, err := filesystem.NewFileFromMultipart(header)
			if err != nil {
				return e.BadRequestError("Invalid image.", err)
			}
			article.Set("images+", file)
		}
		if err := e.App.RunInTransaction(func(tx core.App) error { return saveNewIdentifiedRecord(tx, article) }); err != nil {
			return e.BadRequestError("Unable to publish article.", err)
		}
		hardware, err := hardwareForArticles(e.App, []*core.Record{article})
		if err != nil {
			return e.InternalServerError("Article published but linked hardware could not be loaded.", err)
		}
		return e.JSON(201, reviewArticleData(article, hardware))
	})
}
