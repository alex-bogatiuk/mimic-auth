package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/playwright-community/playwright-go"
)

// LoginRequest описывает входные данные для запроса
type LoginRequest struct {
	URL            string `json:"url"`
	Username       string `json:"username"`
	Password       string `json:"password"`
	UsernameField  string `json:"username_field"`
	PasswordField  string `json:"password_field"`
	SubmitSelector string `json:"submit_selector"`
	PostLoginURL   string `json:"post_login_URL,omitempty"` // Новый необязательный параметр
}

// LoginResponse описывает ответ сервиса
type LoginResponse struct {
	Cookies        []map[string]interface{} `json:"cookies"`
	Headers        map[string]string        `json:"headers"`
	RequestHeaders map[string]string        `json:"requestHeaders,omitempty"`
	CookieString   string                   `json:"cookieString,omitempty"` // Новое поле
	Error          string                   `json:"error,omitempty"`
}

// PlaywrightService управляет браузером
type PlaywrightService struct {
	pw *playwright.Playwright
}

// NewPlaywrightService создаёт сервис с настроенным браузером
func NewPlaywrightService() (*PlaywrightService, error) {
	err := playwright.Install()
	if err != nil {
		return nil, fmt.Errorf("failed to install Playwright: %v", err)
	}

	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to start Playwright: %v", err)
	}

	return &PlaywrightService{pw: pw}, nil
}

// Close закрывает браузер
func (s *PlaywrightService) Close() {
	if err := s.pw.Stop(); err != nil {
		log.Printf("Failed to stop Playwright: %v", err)
	}
}

// emulateHumanBehavior эмулирует поведение пользователя в течение ~10 секунд
func emulateHumanBehavior(page playwright.Page, stage string, currentField string) error {
	switch stage {
	case "before_username", "before_password":
		// Переместить курсор мыши к текущему полю
		box, err := page.Locator(currentField).BoundingBox()
		if err != nil {
			log.Printf("Failed to get bounding box for %s: %v", currentField, err)
			return nil
		}
		x := box.X + box.Width/2
		y := box.Y + box.Height/2
		if err := page.Mouse().Move(x, y); err != nil {
			log.Printf("Failed to move mouse: %v", err)
		}
		time.Sleep(321 * time.Millisecond)
	case "after_username", "after_password":
		// Проверить, есть ли прокручиваемый контент
		isScrollable, err := page.Evaluate(`document.documentElement.scrollHeight > window.innerHeight`)
		if err == nil && isScrollable.(bool) {
			scrollAmount := rand.Float64() * 200
			if _, err := page.Evaluate(fmt.Sprintf("window.scrollTo(0, %f)", scrollAmount)); err != nil {
				log.Printf("Failed to scroll: %v", err)
			}
			time.Sleep(567 * time.Millisecond)
		}
		// Случайное движение мыши
		for i := 0; i < 2; i++ {
			x := float64(rand.Intn(1407))
			y := float64(rand.Intn(903))
			if err := page.Mouse().Move(x, y, playwright.MouseMoveOptions{Steps: playwright.Int(10)}); err != nil {
				log.Printf("Failed to move mouse: %v", err)
			}
			time.Sleep(time.Duration(rand.Intn(300)+321) * time.Millisecond)
		}
	case "before_submit":
		// Переместить курсор мыши к кнопке отправки
		box, err := page.Locator(currentField).BoundingBox()
		if err != nil {
			log.Printf("Failed to get bounding box for %s: %v", currentField, err)
			return nil
		}
		x := box.X + box.Width/2
		y := box.Y + box.Height/2
		if err := page.Mouse().Move(x, y); err != nil {
			log.Printf("Failed to move mouse: %v", err)
		}
		time.Sleep(333 * time.Millisecond)
	default:
		// Общий случай: случайные действия
		for i := 0; i < 3; i++ {
			x := float64(rand.Intn(1405))
			y := float64(rand.Intn(903))
			if err := page.Mouse().Move(x, y, playwright.MouseMoveOptions{Steps: playwright.Int(10)}); err != nil {
				log.Printf("Failed to move mouse: %v", err)
			}
			time.Sleep(time.Duration(rand.Intn(500)+123) * time.Millisecond)
		}
		isScrollable, err := page.Evaluate(`document.documentElement.scrollHeight > window.innerHeight`)
		if err == nil && isScrollable.(bool) {
			scrollAmount := rand.Float64() * 600
			if _, err := page.Evaluate(fmt.Sprintf("window.scrollTo(0, %f)", scrollAmount)); err != nil {
				log.Printf("Failed to scroll: %v", err)
			}
			time.Sleep(time.Duration(rand.Intn(2000)+1234) * time.Millisecond)
		}
		elements, err := page.QuerySelectorAll("a, button")
		if err == nil && len(elements) > 0 {
			idx := rand.Intn(len(elements))
			if err := elements[idx].Hover(); err != nil {
				log.Printf("Failed to hover: %v", err)
			}
			time.Sleep(time.Duration(rand.Intn(1000)+567) * time.Millisecond)
		}
	}
	return nil
}

// Login выполняет вход и возвращает куки, заголовки ответа и заголовки запросов
func (s *PlaywrightService) Login(req LoginRequest) (LoginResponse, error) {
	resp := LoginResponse{
		Cookies:        []map[string]interface{}{},
		Headers:        make(map[string]string),
		RequestHeaders: make(map[string]string),
	}

	// Случайные параметры для маскировки
	rand.Seed(time.Now().UnixNano())
	width := 1407
	height := 903

	// Запуск браузера
	browser, err := s.pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(false),
		Args: []string{
			"--disable-blink-features=AutomationControlled",
			"--disable-extensions",
			"--disable-gpu",
			fmt.Sprintf("--window-size=%d,%d", width, height),
		},
	})
	if err != nil {
		return resp, fmt.Errorf("failed to launch browser: %v", err)
	}
	defer browser.Close()

	// Создание контекста с маскировкой
	ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
		UserAgent:         playwright.String("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36"),
		Viewport:          &playwright.Size{Width: width, Height: height},
		Screen:            &playwright.Size{Width: width, Height: height},
		DeviceScaleFactor: playwright.Float(1),
		IsMobile:          playwright.Bool(false),
		HasTouch:          playwright.Bool(false),
		JavaScriptEnabled: playwright.Bool(true),
	})
	if err != nil {
		return resp, fmt.Errorf("failed to create browser context: %v", err)
	}
	defer ctx.Close()

	// Открытие страницы
	page, err := ctx.NewPage()
	if err != nil {
		return resp, fmt.Errorf("failed to create page: %v", err)
	}

	// Отключение WebDriver через Evaluate
	if _, err := page.Evaluate(`Object.defineProperty(navigator, 'webdriver', {get: () => undefined})`); err != nil {
		return resp, fmt.Errorf("failed to disable webdriver via evaluate: %v", err)
	}

	// Захват заголовков ответа для страницы логина
	var headers map[string]string
	ctx.OnRequest(func(request playwright.Request) {
		if request.URL() == req.URL {
			ctx.OnResponse(func(response playwright.Response) {
				if response.URL() == req.URL {
					headers = make(map[string]string)
					for k, v := range response.Headers() {
						headers[k] = v
					}
				}
			})
		}
	})

	// Навигация на страницу логина
	if _, err := page.Goto(req.URL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
		Timeout:   playwright.Float(60000),
	}); err != nil {
		resp.Error = fmt.Sprintf("failed to navigate to %s: %v", req.URL, err)
		return resp, err
	}

	// Ожидание поля ввода
	if err := page.Locator(req.UsernameField).WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(10000),
	}); err != nil {
		resp.Error = fmt.Sprintf("username field %s not visible: %v", req.UsernameField, err)
		return resp, err
	}

	time.Sleep(3 * time.Second)

	// Эмуляция поведения и вход
	// После ожидания поля логина
	if err := emulateHumanBehavior(page, "before_username", req.UsernameField); err != nil {
		log.Printf("Human behavior emulation failed: %v", err)
	}
	// Заполнение поля логина с имитацией набора текста
	if err := page.Locator(req.UsernameField).PressSequentially(req.Username, playwright.LocatorPressSequentiallyOptions{
		Delay: playwright.Float(50), // Задержка 50 мс между символами
	}); err != nil {
		resp.Error = fmt.Sprintf("failed to type username: %v", err)
		return resp, err
	}
	if err := emulateHumanBehavior(page, "after_username", req.UsernameField); err != nil {
		log.Printf("Human behavior emulation failed: %v", err)
	}
	// Пароль
	if err := emulateHumanBehavior(page, "before_password", req.PasswordField); err != nil {
		log.Printf("Human behavior emulation failed: %v", err)
	}
	// Заполнение логина с имитацией набора текста
	if err := page.Locator(req.PasswordField).PressSequentially(req.Password, playwright.LocatorPressSequentiallyOptions{
		Delay: playwright.Float(48),
	}); err != nil {
		resp.Error = fmt.Sprintf("failed to type password: %v", err)
		return resp, err
	}
	if err := emulateHumanBehavior(page, "after_password", req.PasswordField); err != nil {
		log.Printf("Human behavior emulation failed: %v", err)
	}

	// Вход
	if err := emulateHumanBehavior(page, "before_submit", req.SubmitSelector); err != nil {
		log.Printf("Human behavior emulation failed: %v", err)
	}

	time.Sleep(1 * time.Second)
	// Заполнение пароля с имитацией набора текста
	if err := page.Locator(req.SubmitSelector).Click(); err != nil {
		resp.Error = fmt.Sprintf("failed to type сlick SubmitSelector: %v", err)
		return resp, err
	}

	// Ожидание загрузки после отправки формы
	if err := page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		State:   playwright.LoadStateNetworkidle,
		Timeout: playwright.Float(10000),
	}); err != nil {
		log.Printf("Failed to wait for network idle: %v", err)
	}

	// Проверка успешности авторизации (например, ожидание редиректа или элемента)
	// Пример: ожидание элемента, указывающего на успешный вход (замените селектор на реальный)
	if err := page.Locator("body.logged-in, .dashboard, #user-menu").WaitFor(playwright.LocatorWaitForOptions{
		State:   playwright.WaitForSelectorStateVisible,
		Timeout: playwright.Float(10000),
	}); err != nil {
		resp.Error = fmt.Sprintf("failed to confirm login success: %v", err)
		return resp, err
	}

	time.Sleep(1 * time.Second)

	// Захват всех заголовков запросов после перехода на postLoginURL
	var allRequestHeaders []map[string]string
	var foundAuthorization bool
	if req.PostLoginURL != "" {
		ctx.OnRequest(func(request playwright.Request) {
			// Захватываем заголовки всех запросов после перехода
			headers := make(map[string]string)
			for k, v := range request.Headers() {
				headers[k] = v
			}
			allRequestHeaders = append(allRequestHeaders, headers)
			// Проверяем, есть ли Authorization
			if auth, ok := headers["authorization"]; ok && auth != "" {
				resp.RequestHeaders = headers // Сохраняем заголовки с Authorization
				foundAuthorization = true
			}
		})

		// Переход на postLoginURL
		if _, err := page.Goto(req.PostLoginURL, playwright.PageGotoOptions{
			WaitUntil: playwright.WaitUntilStateDomcontentloaded,
			Timeout:   playwright.Float(60000),
		}); err != nil {
			resp.Error = fmt.Sprintf("failed to navigate to postLoginURL %s: %v", req.PostLoginURL, err)
			return resp, err
		}

		// Ожидание загрузки страницы и дополнительных запросов
		if err := page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
			State:   playwright.LoadStateNetworkidle,
			Timeout: playwright.Float(15000), // Увеличенный таймаут для асинхронных запросов
		}); err != nil {
			log.Printf("Failed to wait for network idle on postLoginURL: %v", err)
		}

		// Дополнительная пауза для асинхронных запросов
		time.Sleep(2 * time.Second)

	}

	// Если Authorization не найден, сохраняем последние заголовки или сообщение
	if !foundAuthorization && len(allRequestHeaders) > 0 {
		resp.RequestHeaders = allRequestHeaders[len(allRequestHeaders)-1]
	} else if !foundAuthorization {
		resp.RequestHeaders = map[string]string{"Status": "Request headers not captured or no Authorization found"}
	}

	// Получение куки
	cookies, err := ctx.Cookies()
	if err != nil {
		resp.Error = fmt.Sprintf("failed to get cookies: %v", err)
		return resp, err
	}
	var cookieStrings []string
	for _, cookie := range cookies {
		resp.Cookies = append(resp.Cookies, map[string]interface{}{
			"name":     cookie.Name,
			"value":    cookie.Value,
			"domain":   cookie.Domain,
			"path":     cookie.Path,
			"expires":  float64(cookie.Expires),
			"secure":   cookie.Secure,
			"httpOnly": cookie.HttpOnly,
		})
		// Формируем строку для каждой куки
		cookieStrings = append(cookieStrings, fmt.Sprintf("%s=%s", cookie.Name, cookie.Value))
	}
	// Объединяем куки в строку с разделителем "; "
	resp.CookieString = strings.Join(cookieStrings, "; ")

	// Получение заголовков ответа
	if headers == nil {
		resp.Headers = map[string]string{"Status": "Headers not captured"}
	} else {
		resp.Headers = headers
	}

	return resp, nil
}

// handleLogin обрабатывает HTTP-запрос
func (s *PlaywrightService) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.URL == "" || req.Username == "" || req.Password == "" ||
		req.UsernameField == "" || req.PasswordField == "" || req.SubmitSelector == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	resp, err := s.Login(req)
	w.Header().Set("Content-Type", "application/json")

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		if encodeErr := json.NewEncoder(w).Encode(resp); encodeErr != nil {
			log.Printf("Failed to encode error response: %v", encodeErr)
			return
		}
		return
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("Failed to encode response: %v", err)
		return
	}
}

func main() {
	service, err := NewPlaywrightService()
	if err != nil {
		log.Fatalf("Failed to start service: %v", err)
	}
	defer service.Close()

	router := mux.NewRouter()
	router.HandleFunc("/login", service.handleLogin).Methods("POST")

	server := &http.Server{
		Addr:         ":8088",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 120 * time.Second, // Увеличено до 120 секунд
		IdleTimeout:  120 * time.Second,
	}

	log.Println("Server starting on :8088")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}
