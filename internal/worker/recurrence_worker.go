package worker

import (
	"context"
	"log"
	"time"

	taskusecase "example.com/taskservice/internal/usecase/task"
)

// RecurrenceWorker - фоновый воркер который раз в 24 часа проверяет
// все периодические задачи и догенерирует вхождения если горизонт
// сгенерированных дат подходит к концу.
type RecurrenceWorker struct {
	usecase  taskusecase.Usecase
	interval time.Duration
}

func NewRecurrenceWorker(usecase taskusecase.Usecase) *RecurrenceWorker {
	return &RecurrenceWorker{
		usecase:  usecase,
		interval: 24 * time.Hour,
	}
}

// Run запускает воркер. Блокирует горутину до отмены контекста.
// При старте сразу выполняет первый прогон не дожидаясь тика.
func (w *RecurrenceWorker) Run(ctx context.Context) {
	log.Println("[worker] recurrence worker started")

	// первый прогон сразу при старте
	w.run(ctx)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.run(ctx)
		case <-ctx.Done():
			log.Println("[worker] recurrence worker stopped")
			return
		}
	}
}

// run выполняет один прогон, вызывает ExtendOccurrences и логирует результат.
func (w *RecurrenceWorker) run(ctx context.Context) {
	log.Println("[worker] extending occurrences...")

	if err := w.usecase.ExtendOccurrences(ctx); err != nil {
		log.Printf("[worker] error extending occurrences: %v\n", err)
		return
	}

	log.Println("[worker] occurrences extended successfully")
}
