package main

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/authservice/genproto"
)

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

type authService struct {
	pb.UnimplementedAuthServiceServer
	db *sql.DB
}

func (s *authService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	username := strings.TrimSpace(req.GetUsername())
	if username == "" {
		return nil, status.Errorf(codes.InvalidArgument, "username is required")
	}
	if !usernameRegex.MatchString(username) {
		return nil, status.Errorf(codes.InvalidArgument, "username must be 3-32 characters: letters, numbers, underscore only")
	}

	userID := uuid.New().String()
	usernameLower := strings.ToLower(username)
	now := time.Now().Unix()

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (user_id, username, username_lower, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		userID, username, usernameLower, now, now,
	)
	if err != nil && isUndefinedUsersTable(err) {
		if migErr := EnsureUsersSchema(s.db); migErr != nil {
			log.Errorf("Register: ensure schema after missing users table: %v", migErr)
		} else {
			_, err = s.db.ExecContext(ctx,
				`INSERT INTO users (user_id, username, username_lower, created_at, updated_at)
				 VALUES ($1, $2, $3, $4, $5)`,
				userID, username, usernameLower, now, now,
			)
		}
	}
	if err != nil {
		if isUniqueViolation(err) {
			return nil, status.Errorf(codes.AlreadyExists, "username '%s' is already registered", username)
		}
		log.Errorf("Register DB error: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to create user")
	}

	log.Infof("[Register] created user_id=%s username=%s", userID, username)
	return &pb.RegisterResponse{
		UserId:   userID,
		Username: username,
	}, nil
}

func (s *authService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	username := strings.TrimSpace(req.GetUsername())
	if username == "" {
		return nil, status.Errorf(codes.InvalidArgument, "username is required")
	}

	usernameLower := strings.ToLower(username)
	var userID, storedUsername string
	err := s.db.QueryRowContext(ctx,
		`SELECT user_id, username FROM users WHERE username_lower = $1`,
		usernameLower,
	).Scan(&userID, &storedUsername)
	if err != nil && isUndefinedUsersTable(err) {
		if migErr := EnsureUsersSchema(s.db); migErr != nil {
			log.Errorf("Login: ensure schema after missing users table: %v", migErr)
		} else {
			err = s.db.QueryRowContext(ctx,
				`SELECT user_id, username FROM users WHERE username_lower = $1`,
				usernameLower,
			).Scan(&userID, &storedUsername)
		}
	}
	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "no user with username '%s'", username)
	}
	if err != nil {
		log.Errorf("Login DB error: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to look up user")
	}

	log.Infof("[Login] user_id=%s username=%s", userID, storedUsername)
	return &pb.LoginResponse{
		UserId:   userID,
		Username: storedUsername,
	}, nil
}

func (s *authService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	userID := strings.TrimSpace(req.GetUserId())
	if userID == "" {
		return nil, status.Errorf(codes.InvalidArgument, "user_id is required")
	}

	var username string
	var createdAt int64
	err := s.db.QueryRowContext(ctx,
		`SELECT username, created_at FROM users WHERE user_id = $1`,
		userID,
	).Scan(&username, &createdAt)
	if err != nil && isUndefinedUsersTable(err) {
		if migErr := EnsureUsersSchema(s.db); migErr != nil {
			log.Errorf("GetUser: ensure schema after missing users table: %v", migErr)
		} else {
			err = s.db.QueryRowContext(ctx,
				`SELECT username, created_at FROM users WHERE user_id = $1`,
				userID,
			).Scan(&username, &createdAt)
		}
	}
	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "no user with id '%s'", userID)
	}
	if err != nil {
		log.Errorf("GetUser DB error: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to look up user")
	}

	return &pb.GetUserResponse{
		UserId:    userID,
		Username:  username,
		CreatedAt: createdAt,
	}, nil
}

func isUniqueViolation(err error) bool {
	return strings.Contains(err.Error(), "duplicate key value violates unique constraint") ||
		strings.Contains(err.Error(), "unique constraint")
}

// isUndefinedUsersTable detects PostgreSQL undefined_table (42P01). These RPCs
// only use the users relation; 42P01 means the table is missing (e.g. Postgres
// was recreated while authservice kept running).
func isUndefinedUsersTable(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "42P01"
}
