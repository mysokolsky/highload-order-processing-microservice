package server

import (
	"encoding/json"
	"net/http"

	"demo-service/internal/orders"
	"github.com/go-chi/chi/v5"
)

// ErrorResponse представляет ответ с ошибкой
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code"`
}

// StatsResponse представляет статистику сервиса
type StatsResponse struct {
	Message string `json:"message"`
}

// handleGetOrder обрабатывает GET /order/{order_uid}
func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	orderUID := chi.URLParam(r, "order_uid")
	if orderUID == "" {
		s.sendError(w, "order_uid parameter is required", http.StatusBadRequest)
		return
	}

	// Проверяем валидность order_uid
	if !isValidOrderUID(orderUID) {
		s.sendError(w, "invalid order_uid format", http.StatusBadRequest)
		return
	}

	// Получаем заказ через репозиторий (кеш или база данных)
	order, err := s.repository.GetOrder(r.Context(), orderUID)
	if err != nil {
		if err == orders.ErrOrderNotFound {
			s.sendError(w, "order not found", http.StatusNotFound)
			return
		}
		s.sendError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	s.sendJSON(w, order)
}

// handleIndex обслуживает главную страницу
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Поиск заказов</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { 
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container { 
            max-width: 1200px;
            margin: 0 auto;
            background: white;
            border-radius: 12px;
            box-shadow: 0 10px 30px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .header {
            background: #2c3e50;
            color: white;
            padding: 30px;
            text-align: center;
        }
        .header h1 { 
            font-size: 2.5em;
            margin-bottom: 10px;
        }
        .header p {
            font-size: 1.1em;
            opacity: 0.9;
        }
        .search-section {
            padding: 40px;
            text-align: center;
            border-bottom: 1px solid #eee;
        }
        .search-form {
            display: flex;
            gap: 15px;
            max-width: 600px;
            margin: 0 auto;
        }
        .search-input {
            flex: 1;
            padding: 15px 20px;
            border: 2px solid #ddd;
            border-radius: 8px;
            font-size: 16px;
            transition: border-color 0.3s;
        }
        .search-input:focus {
            outline: none;
            border-color: #667eea;
        }
        .search-button {
            padding: 15px 30px;
            background: #667eea;
            color: white;
            border: none;
            border-radius: 8px;
            cursor: pointer;
            font-size: 16px;
            font-weight: 500;
            transition: background 0.3s;
        }
        .search-button:hover {
            background: #5a67d8;
        }
        .results-section {
            padding: 40px;
            min-height: 400px;
        }
        .loading {
            text-align: center;
            color: #666;
            font-size: 18px;
        }
        .error {
            text-align: center;
            color: #e53e3e;
            font-size: 18px;
        }
        .order-card {
            background: #f8f9fa;
            border-radius: 8px;
            padding: 30px;
            margin: 20px 0;
        }
        .order-header {
            border-bottom: 2px solid #e2e8f0;
            padding-bottom: 20px;
            margin-bottom: 20px;
        }
        .order-id {
            font-size: 1.5em;
            font-weight: bold;
            color: #2d3748;
            margin-bottom: 10px;
        }
        .order-meta {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 10px;
            color: #4a5568;
        }
        .section {
            margin: 25px 0;
        }
        .section-title {
            font-size: 1.3em;
            font-weight: 600;
            color: #2d3748;
            margin-bottom: 15px;
            border-left: 4px solid #667eea;
            padding-left: 15px;
        }
        .info-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 15px;
        }
        .info-item {
            display: flex;
            justify-content: space-between;
            padding: 10px 15px;
            background: white;
            border-radius: 6px;
            border-left: 3px solid #e2e8f0;
        }
        .info-label {
            font-weight: 500;
            color: #4a5568;
        }
        .info-value {
            color: #2d3748;
            font-weight: 400;
        }
        .items-table {
            width: 100%;
            border-collapse: collapse;
            margin-top: 15px;
            background: white;
            border-radius: 6px;
            overflow: hidden;
        }
        .items-table th,
        .items-table td {
            padding: 12px 15px;
            text-align: left;
            border-bottom: 1px solid #e2e8f0;
        }
        .items-table th {
            background: #f7fafc;
            font-weight: 600;
            color: #2d3748;
        }
        .no-results {
            text-align: center;
            color: #666;
            font-size: 18px;
            margin-top: 50px;
        }
        @media (max-width: 768px) {
            .search-form { flex-direction: column; }
            .info-grid { grid-template-columns: 1fr; }
            .order-meta { grid-template-columns: 1fr; }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🔍 Поиск заказов</h1>
            <p>Введите ID заказа для получения подробной информации</p>
        </div>
        
        <div class="search-section">
            <form class="search-form" onsubmit="searchOrder(event)">
                <input 
                    type="text" 
                    class="search-input" 
                    id="orderIdInput" 
                    placeholder="Введите order_uid (например: b563feb7b2b84b6test)"
                    required
                >
                <button type="submit" class="search-button">Найти заказ</button>
            </form>
        </div>
        
        <div class="results-section">
            <div id="results"></div>
        </div>
    </div>

    <script>
        async function searchOrder(event) {
            event.preventDefault();
            
            const orderUID = document.getElementById('orderIdInput').value.trim();
            const resultsDiv = document.getElementById('results');
            
            if (!orderUID) {
                resultsDiv.innerHTML = '<div class="error">Введите ID заказа</div>';
                return;
            }
            
            resultsDiv.innerHTML = '<div class="loading">Поиск заказа...</div>';
            
            try {
                const response = await fetch(` + "`/order/${orderUID}`" + `);
                
                if (!response.ok) {
                    if (response.status === 404) {
                        resultsDiv.innerHTML = '<div class="error">Заказ не найден</div>';
                    } else {
                        resultsDiv.innerHTML = '<div class="error">Ошибка сервера</div>';
                    }
                    return;
                }
                
                const order = await response.json();
                displayOrder(order);
                
            } catch (error) {
                resultsDiv.innerHTML = '<div class="error">Ошибка соединения с сервером</div>';
            }
        }
        
        function displayOrder(order) {
            const resultsDiv = document.getElementById('results');
            
            const html = ` + "`" + `
                <div class="order-card">
                    <div class="order-header">
                        <div class="order-id">Заказ: ${order.order_uid}</div>
                        <div class="order-meta">
                            <div><strong>Трек-номер:</strong> ${order.track_number}</div>
                            <div><strong>Точка входа:</strong> ${order.entry}</div>
                            <div><strong>Локаль:</strong> ${order.locale}</div>
                            <div><strong>Дата создания:</strong> ${new Date(order.date_created).toLocaleString('ru-RU')}</div>
                        </div>
                    </div>
                    
                    <div class="section">
                        <div class="section-title">📦 Информация о доставке</div>
                        <div class="info-grid">
                            <div class="info-item">
                                <span class="info-label">Получатель:</span>
                                <span class="info-value">${order.delivery.name}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Телефон:</span>
                                <span class="info-value">${order.delivery.phone}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Город:</span>
                                <span class="info-value">${order.delivery.city}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Адрес:</span>
                                <span class="info-value">${order.delivery.address}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Регион:</span>
                                <span class="info-value">${order.delivery.region}</span>
                            </div>
                            ${order.delivery.zip ? ` + "`" + `<div class="info-item">
                                <span class="info-label">Индекс:</span>
                                <span class="info-value">${order.delivery.zip}</span>
                            </div>` + "`" + ` : ''}
                            ${order.delivery.email ? ` + "`" + `<div class="info-item">
                                <span class="info-label">Email:</span>
                                <span class="info-value">${order.delivery.email}</span>
                            </div>` + "`" + ` : ''}
                        </div>
                    </div>
                    
                    <div class="section">
                        <div class="section-title">💳 Информация об оплате</div>
                        <div class="info-grid">
                            <div class="info-item">
                                <span class="info-label">Сумма заказа:</span>
                                <span class="info-value">${order.payment.amount} ${order.payment.currency}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Стоимость доставки:</span>
                                <span class="info-value">${order.payment.delivery_cost} ${order.payment.currency}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Стоимость товаров:</span>
                                <span class="info-value">${order.payment.goods_total} ${order.payment.currency}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Провайдер:</span>
                                <span class="info-value">${order.payment.provider}</span>
                            </div>
                            <div class="info-item">
                                <span class="info-label">Дата платежа:</span>
                                <span class="info-value">${new Date(order.payment.payment_dt * 1000).toLocaleString('ru-RU')}</span>
                            </div>
                            ${order.payment.bank ? ` + "`" + `<div class="info-item">
                                <span class="info-label">Банк:</span>
                                <span class="info-value">${order.payment.bank}</span>
                            </div>` + "`" + ` : ''}
                        </div>
                    </div>
                    
                    <div class="section">
                        <div class="section-title">🛍️ Товары в заказе</div>
                        <table class="items-table">
                            <thead>
                                <tr>
                                    <th>Название</th>
                                    <th>Цена</th>
                                    <th>Скидка</th>
                                    <th>Итоговая цена</th>
                                    <th>Бренд</th>
                                    <th>Размер</th>
                                    <th>Статус</th>
                                </tr>
                            </thead>
                            <tbody>
                                ${order.items.map(item => ` + "`" + `
                                    <tr>
                                        <td>${item.name || 'Без названия'}</td>
                                        <td>${item.price} ${order.payment.currency}</td>
                                        <td>${item.sale}%</td>
                                        <td>${item.total_price} ${order.payment.currency}</td>
                                        <td>${item.brand || '-'}</td>
                                        <td>${item.size || '-'}</td>
                                        <td>${item.status}</td>
                                    </tr>
                                ` + "`" + `).join('')}
                            </tbody>
                        </table>
                    </div>
                </div>
            ` + "`" + `;
            
            resultsDiv.innerHTML = html;
        }
        
        // Автофокус на поле ввода при загрузке страницы
        document.addEventListener('DOMContentLoaded', function() {
            document.getElementById('orderIdInput').focus();
        });
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

// handleStats возвращает статистику сервиса
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := StatsResponse{
		Message: "Service is running",
	}

	s.sendJSON(w, stats)
}

// Вспомогательные функции

// sendJSON отправляет JSON ответ
func (s *Server) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}

// sendError отправляет ответ с ошибкой
func (s *Server) sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	errorResp := ErrorResponse{
		Error:   http.StatusText(code),
		Message: message,
		Code:    code,
	}

	json.NewEncoder(w).Encode(errorResp)
}

// isValidOrderUID проверяет валидность order_uid
func isValidOrderUID(orderUID string) bool {
	if len(orderUID) == 0 || len(orderUID) > 32 {
		return false
	}

	for _, char := range orderUID {
		if !((char >= 'a' && char <= 'z') || (char >= '0' && char <= '9')) {
			return false
		}
	}

	return true
}
