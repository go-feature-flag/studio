package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gofeatureflag/flag-management-system/server/management/model"
	"github.com/gofeatureflag/flag-management-system/server/management/repository"
)

// RelayProxySecret returns the company's relay proxy secret, or nil when none
// was generated yet.
func (s *CompanyService) RelayProxySecret(ctx context.Context, companyID string) (*model.RelayProxySecret, error) {
	return s.companies.GetRelayProxySecret(ctx, companyID)
}

// RotateRelayProxySecret generates a new relay proxy secret for the company.
// The replaced one stays valid for req.KeepPreviousSeconds, so relay proxies
// can move to the new one. An active previous secret must expire or be
// explicitly revoked before another rotation.
func (s *CompanyService) RotateRelayProxySecret(
	ctx context.Context, actor model.Actor, companyID string, req *model.RotateRelayProxySecretRequest,
) (*model.RelayProxySecret, error) {
	if req.KeepPreviousSeconds < 0 || req.KeepPreviousSeconds > model.MaxRelayProxyPreviousSecretSeconds {
		msg := fmt.Sprintf("keepPreviousSeconds must be between 0 and %d", model.MaxRelayProxyPreviousSecretSeconds)
		return nil, model.ValidationErrors{{Field: "keepPreviousSeconds", Message: msg}}
	}
	keep := time.Duration(req.KeepPreviousSeconds) * time.Second
	rs, err := s.companies.SetRelayProxySecret(ctx, companyID, newSecret("goff_rp_"), keep)
	if errors.Is(err, repository.ErrRelayProxyPreviousSecretActive) {
		return nil, &publicError{kind: ErrConflict, cause: err,
			msg: "previous relay proxy secret is still valid; wait for it to expire or revoke it before rotating again"}
	}
	if err != nil {
		return nil, writeError(err)
	}
	// The secrets themselves are never logged, only when they changed.
	_ = s.audit.Record(ctx, nil, repository.AuditInput{
		Actor: actor, CompanyID: &companyID,
		Action: model.AuditActionUpdate, TargetType: model.AuditTargetCompany, TargetID: companyID,
		After: map[string]any{
			"relayProxySecretCreatedAt":         rs.CreatedAt,
			"relayProxyPreviousSecretExpiresAt": rs.PreviousExpiresAt,
		},
	})
	return rs, nil
}

// RevokePreviousRelayProxySecret stops accepting the secret the last rotation
// replaced, before its expiry. Revoking when there is none is a no-op.
func (s *CompanyService) RevokePreviousRelayProxySecret(
	ctx context.Context, actor model.Actor, companyID string,
) error {
	if err := s.companies.RevokePreviousRelayProxySecret(ctx, companyID); err != nil {
		return writeError(err)
	}
	_ = s.audit.Record(ctx, nil, repository.AuditInput{
		Actor: actor, CompanyID: &companyID,
		Action: model.AuditActionUpdate, TargetType: model.AuditTargetCompany, TargetID: companyID,
		After: map[string]any{"relayProxyPreviousSecretExpiresAt": nil},
	})
	return nil
}

// CompanyIDByRelayProxySecret returns the company a relay proxy secret
// belongs to, or ErrUnauthenticated.
func (s *CompanyService) CompanyIDByRelayProxySecret(ctx context.Context, secret string) (string, error) {
	id, err := s.companies.IDByRelayProxySecret(ctx, secret)
	if errors.Is(err, repository.ErrNotFound) {
		return "", ErrUnauthenticated
	}
	return id, err
}

// RelayProxyFlagSets returns the company's flagsets as the flagSets of a relay
// proxy configuration. Each one reads its flags back from Studio with an http
// retriever: flagsURL gives the URL of a flagset's flags, and authorization is
// the header the relay proxy authenticated with, so Studio never re-reads the
// secret.
func (s *FlagsetService) RelayProxyFlagSets(
	ctx context.Context, companyID string, flagsURL func(flagsetID string) string, authorization string,
) (*model.RelayProxyFile, error) {
	flagsets, err := s.repo.ListForRelayProxy(ctx, companyID)
	if err != nil {
		return nil, err
	}
	file := &model.RelayProxyFile{FlagSets: []model.RelayProxyFlagSet{}}
	for _, fs := range flagsets {
		// The relay proxy rejects the whole document for one flagset without API keys.
		if len(fs.APIKeys) == 0 {
			continue
		}
		file.FlagSets = append(file.FlagSets, model.RelayProxyFlagSet{
			Name:       fs.ID,
			APIKeys:    fs.APIKeys,
			FileFormat: "json",
			Retrievers: []model.RelayProxyRetriever{{
				Kind:    "http",
				URL:     flagsURL(fs.ID),
				Headers: map[string][]string{"Authorization": {authorization}},
			}},
			Notifiers:                   relayProxyNotifiers(fs.Notifiers),
			Exporters:                   relayProxyExporters(fs.Exporters),
			EvaluationContextEnrichment: fs.EvaluationContextEnrichment,
			RelayProxySettings:          fs.RelayProxySettings,
		})
	}
	return file, nil
}

// RelayProxyFlags returns the flags of a flagset of the company as a GO
// Feature Flag JSON flag file.
func (s *FlagsetService) RelayProxyFlags(ctx context.Context, companyID, flagsetID string) ([]byte, error) {
	return s.repo.FlagsForRelayProxy(ctx, companyID, flagsetID)
}

// relayProxyNotifiers keeps the enabled notifiers, in the relay proxy's shape.
func relayProxyNotifiers(ns []model.Notifier) []model.RelayProxyNotifier {
	var out []model.RelayProxyNotifier
	for _, n := range ns {
		if !n.Enabled {
			continue
		}
		out = append(out, model.RelayProxyNotifier{Kind: n.Kind, WebhookURL: n.WebhookURL, EndpointURL: n.EndpointURL,
			Secret: n.Secret, Headers: headerLists(n.Headers)})
	}
	return out
}

// relayProxyExporters keeps the enabled exporters, in the relay proxy's shape.
func relayProxyExporters(es []model.Exporter) []model.RelayProxyExporter {
	var out []model.RelayProxyExporter
	for _, e := range es {
		if !e.Enabled {
			continue
		}
		re := model.RelayProxyExporter{
			Kind: e.Kind, EventType: e.EventType, FlushInterval: e.FlushInterval, MaxEventInMemory: e.MaxEventInMemory,
			OutputDir: e.OutputDir, Format: e.Format, Filename: e.Filename, CsvTemplate: e.CsvTemplate,
			ParquetCompressionCodec: e.ParquetCompressionCodec, Bucket: e.Bucket, Path: e.Path, Container: e.Container,
			AccountName: e.AccountName, AccountKey: e.AccountKey, EndpointURL: e.EndpointURL, Secret: e.Secret,
			Headers: headerLists(e.Headers), Meta: e.Meta, QueueURL: e.QueueURL, LogFormat: e.LogFormat,
			StreamArn: e.StreamArn, StreamName: e.StreamName,
			Topic: e.Topic, ProjectID: e.ProjectID, DatasetID: e.DatasetID, TableName: e.TableName,
			GoogleCredentials: e.GoogleCredentials, AutoMigrate: e.AutoMigrate, TracerName: e.TracerName,
		}
		// The relay proxy reads a kafka exporter's topic from its kafka block.
		if e.Kind == model.ExporterKafka {
			re.Topic = ""
			re.Kafka = &model.RelayProxyKafkaConf{Topic: e.Topic, Addresses: e.Addresses}
		}
		out = append(out, re)
	}
	return out
}

// headerLists gives each header its one value as a list, as the relay proxy
// expects; nil when there are none so the key is left out.
func headerLists(h map[string]string) map[string][]string {
	if len(h) == 0 {
		return nil
	}
	out := make(map[string][]string, len(h))
	for k, v := range h {
		out[k] = []string{v}
	}
	return out
}
