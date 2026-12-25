package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/go-playground/form/v4" // 新增导入

	"time"

	"github.com/justinas/nosurf" // 新增导入
)

// serverError 辅助函数会将错误信息和堆栈跟踪写入 errorLog，
// 然后向用户发送一条通用的 500 内部服务器错误响应。
func (app *application) serverError(w http.ResponseWriter, err error) {
	trace := fmt.Sprintf("%s\n%s", err.Error(), debug.Stack())
	app.errorLog.Output(2, trace)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

// clientError 辅助函数会向用户发送特定的状态码及相应的描述
// 。我们将在本书后面的部分使用它，以便在用户发送的请求出现问题时，返回类似 400 “Bad Request” 的响应。
func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

// 为保持一致，我们还将实现一个 notFound 辅助函数。这只是一个clientError 的便捷封装，用于向用户发送 404 Not Found 响应。
func (app *application) notFound(w http.ResponseWriter) {
	app.clientError(w, http.StatusNotFound)
}

func (app *application) render(w http.ResponseWriter, status int, page string, data *templateData) {
	ts, ok := app.templateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exist", page)
		app.serverError(w, err)
		return
	}
	// 初始化一个新的缓冲区。
	buf := new(bytes.Buffer)

	// 将模板写入缓冲区，而不是直接写入http.ResponseWriter。
	// 如果发生错误，调用我们的 serverError() 辅助函数 ，然后返回。
	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		app.serverError(w, err)
		return
	}

	//如果模板已成功写入缓冲区且未出现任何错误，我们就可以放心地将 HTTP 状态码写入 http.ResponseWriter。
	w.WriteHeader(status)

	// 将缓冲区的内容写入 http.ResponseWriter。注意：此处是另一个我们将
	// http.ResponseWriter 传递给一个接受 io.Writer 参数的函数的场景。
	buf.WriteTo(w)
}

// 创建一个 newTemplateData() 辅助函数，它返回一个指向 templateData结构体的指针，
// 并用当前年份对其进行初始化。请注意，目前我们尚未在此处使用*http.Request 参数，
func (app *application) newTemplateData(r *http.Request) *templateData {
	return &templateData{
		CurrentYear: time.Now().Year(),
		// 如果存在闪存消息，将其添加到模板数据中。
		Flash: app.sessionManager.PopString(r.Context(), "flash"),
		// 将认证状态添加到模板数据中。
		IsAuthenticated: app.isAuthenticated(r),
		CSRFToken:       nosurf.Token(r), // 添加 CSRF 令牌。
	}
}

// 创建一个新的 decodePostForm() 辅助方法。这里的第二个参数 dst，
// 是我们想要将表单数据解码到的目标目的地。
func (app *application) decodePostForm(r *http.Request, dst any) error {
	// 像我们在 createSnippetPost 处理函数中那样，在请求上调用 ParseForm()。
	err := r.ParseForm()
	if err != nil {
		return err
	}

	// 在我们的解码器实例上调用 Decode()，将目标目的地作为
	// 第一个参数传入。
	err = app.formDecoder.Decode(dst, r.PostForm)
	if err != nil {
		// 如果我们尝试使用无效的目标目的地，Decode() 方法
		// 将返回一个类型为 *form.InvalidDecoderError 的错误。我们使用
		// errors.As() 来检查这一点，并触发 panic，而不是返回
		// 该错误。
		var invalidDecoderError *form.InvalidDecoderError

		if errors.As(err, &invalidDecoderError) {
			panic(err)
		}

		// 对于所有其他错误，我们正常返回它们。
		return err
	}

	return nil
}

func (app *application) isAuthenticated(r *http.Request) bool {
	isAuthenticated, ok := r.Context().Value(isAuthenticatedContextKey).(bool)
	if !ok {
		return false
	}

	return isAuthenticated
}
