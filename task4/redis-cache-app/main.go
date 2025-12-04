package main

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"time"
)

// Глобальная переменная для Redis клиента
var rdb *redis.Client

// Функция инициализации Redis клиента
func initRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Адрес Redis сервера
		Password: "",               // Пароль (если есть)
		DB:       0,                // Номер базы данных
	})
}

// SetCache сохраняет значение в Redis с TTL (время жизни)
func SetCache(key string, value string, ttl time.Duration) error {
	// Создаём контекст с таймаутом (чтобы операция не висела вечно)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // Гарантируем, что контекст будет отменён

	// Устанавливаем значение в Redis
	err := rdb.Set(ctx, key, value, ttl).Err()
	if err != nil {
		return fmt.Errorf("ошибка при сохранении в кэш: %w", err)
	}

	return nil
}

// GetCache получает значение из Redis по ключу
func GetCache(key string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Получаем значение из Redis
	val, err := rdb.Get(ctx, key).Result()
	if err != nil {
		// Проверяем, это ошибка "ключ не найден" или что-то другое
		if err == redis.Nil {
			return "", fmt.Errorf("ключ '%s' не найден в кэше", key)
		}
		return "", fmt.Errorf("ошибка при получении из кэша: %w", err)
	}

	return val, nil
}

// DelCache удаляет значение из Redis по ключу
func DelCache(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Удаляем значение из Redis
	err := rdb.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("ошибка при удалении из кэша: %w", err)
	}

	return nil
}

func main() {
	// Инициализируем подключение к Redis
	initRedis()

	// Проверяем подключение к Redis
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Не удалось подключиться к Redis: %v", err)
	}
	fmt.Println("Успешно подключились к Redis!")

	fmt.Println("\n=== Демонстрация работы кэша ===")

	// 1. Сохраняем значение в кэш
	fmt.Println("1. Сохраняем значение 'bar' по ключу 'foo' на 10 секунд")
	err = SetCache("foo", "bar", 10*time.Second)
	if err != nil {
		fmt.Println("Ошибка при сохранении:", err)
		return
	}
	fmt.Println("✓ Значение успешно сохранено")

	// 2. Получаем значение из кэша
	fmt.Println("\n2. Получаем значение по ключу 'foo'")
	val, err := GetCache("foo")
	if err != nil {
		fmt.Println("Ошибка при получении:", err)
	} else {
		fmt.Printf("✓ Полученное значение: '%s'\n", val)
	}

	// 3. Удаляем значение из кэша
	fmt.Println("\n3. Удаляем значение по ключу 'foo'")
	err = DelCache("foo")
	if err != nil {
		fmt.Println("Ошибка при удалении:", err)
	} else {
		fmt.Println("✓ Значение успешно удалено")
	}

	// 4. Пытаемся получить удалённое значение
	fmt.Println("\n4. Пытаемся получить удалённое значение по ключу 'foo'")
	val, err = GetCache("foo")
	if err != nil {
		fmt.Println("Ожидаемая ошибка:", err)
	} else {
		fmt.Printf("Полученное значение: '%s'\n", val)
	}

	// 5. Дополнительный пример: работа с TTL
	fmt.Println("\n5. Демонстрация TTL (времени жизни)")
	err = SetCache("temp", "временные данные", 3*time.Second)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println("✓ Сохранили временные данные на 3 секунды")

	// Проверяем сразу
	val, err = GetCache("temp")
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("✓ Сразу после сохранения: '%s'\n", val)
	}

	// Ждём 4 секунды и проверяем снова
	fmt.Println("Ждём 4 секунды...")
	time.Sleep(4 * time.Second)

	val, err = GetCache("temp")
	if err != nil {
		fmt.Println("✓ Ожидаемо получили ошибку после истечения TTL:", err)
	} else {
		fmt.Printf("Значение: '%s'\n", val)
	}

	fmt.Println("\n=== Демонстрация завершена ===")
}
