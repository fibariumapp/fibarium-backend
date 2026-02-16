package rest

import (
	"context"

	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"
	authPkg "tma-backend/pkg/auth"
)

func (h *Handler) CreatePaymentInvoice(ctx context.Context, req *rest.CreatePaymentInvoiceReq) (*rest.CreatePaymentInvoiceOK, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	resp, err := h.us.PaymentSvc.CreatePaymentInvoice(ctx, session.UserID, domain.ShopItemID(req.ItemID))
	if err != nil {
		return nil, err
	}

	return &rest.CreatePaymentInvoiceOK{Link: resp.Link}, nil
}

func (h *Handler) GetCurrenciesForPayments(ctx context.Context) ([]rest.Currency, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	items, err := h.us.PaymentSvc.GetCurrencyList(ctx, domain.GetCurrencyListRequest{ActiveForPayments: true})
	if err != nil {
		return nil, err
	}

	return mappingCurrencyArrayToRestArray(items), nil
}

func (h *Handler) GetCurrenciesForWithdrawals(ctx context.Context) ([]rest.Currency, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	items, err := h.us.PaymentSvc.GetCurrencyList(ctx, domain.GetCurrencyListRequest{ActiveForWithdrawals: true})
	if err != nil {
		return nil, err
	}

	return mappingCurrencyArrayToRestArray(items), nil
}
