package server

import (
	"context"
	"fmt"
	"log"
	"sync"

	pb "event-getaway/gen/go"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type subscription struct {
	stream pb.EventGateway_SubscribeServer
	types  map[string]bool
}

type EventGatewayServer struct {
	pb.UnimplementedEventGatewayServer
	subscribers map[string]map[string]*subscription // service -> id -> subscription
	mu          sync.RWMutex
}

func NewEventGetAwayServer() *EventGatewayServer {
	return &EventGatewayServer{
		subscribers: make(map[string]map[string]*subscription),
	}
}

func (s *EventGatewayServer) Subscribe(req *pb.SubscriptionRequest, stream pb.EventGateway_SubscribeServer) error {
	serviceName := req.GetServiceName()

	if serviceName == "" {
		return fmt.Errorf("service is require")
	}

	subID := uuid.New().String()
	sub := &subscription{
		stream: stream,
		types:  make(map[string]bool),
	}

	// Добавляем типы событий в подписку
	for _, et := range req.GetEventTypes() {
		sub.types[et] = true
	}

	s.mu.Lock()
	// Добавляем ServiceName если нет
	if _, ok := s.subscribers[serviceName]; !ok {
		s.subscribers[serviceName] = make(map[string]*subscription)
	}
	// Регистрируем подписчика
	s.subscribers[serviceName][subID] = sub
	s.mu.Unlock()

	log.Printf("New subscriber: %s (%s)", serviceName, subID)

	// Ждем пока соединение активно
	<-stream.Context().Done()

	// Удаляем подписчика при отключении
	s.mu.Lock()
	delete(s.subscribers[serviceName], subID)
	if len(s.subscribers[serviceName]) == 0 {
		delete(s.subscribers, serviceName)
	}
	s.mu.Unlock()

	log.Printf("Subscriber disconnected: %s (%s)", serviceName, subID)
	return nil
}

func (s *EventGatewayServer) Publish(ctx context.Context, event *pb.Event) (*pb.PublishResponse, error) {
	if event.GetType() == "" {
		return nil, status.Error(codes.InvalidArgument, "event type is required")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var wg sync.WaitGroup
	sendErrors := make(chan error, 10)

	// Рассылка всем подходящим подписчикам
	for serviceName, subs := range s.subscribers {
		for subID, sub := range subs {
			// Проверяем, подписан ли сервис на этот тип события
			if _, ok := sub.types[event.GetType()]; ok || len(sub.types) == 0 {
				wg.Add(1)
				go func(sub *subscription, serviceName, subID string) {
					defer wg.Done()
					if err := sub.stream.Send(event); err != nil {
						log.Printf("Failed to send to %s (%s): %v", serviceName, subID, err)
						sendErrors <- err
					}
				}(sub, serviceName, subID)
			}
		}
	}

	wg.Wait()
	close(sendErrors)

	// Проверяем были ли ошибки отправки
	for err := range sendErrors {
		if err != nil {
			return &pb.PublishResponse{
				Success: false,
				Message: "some deliveries failed",
			}, nil
		}
	}

	return &pb.PublishResponse{
		Success: true,
		Message: "event published successfully",
	}, nil
}
