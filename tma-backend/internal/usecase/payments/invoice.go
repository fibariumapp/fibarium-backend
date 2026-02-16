package payments

import (
	"context"
	"errors"
	"time"

	"tma-backend/internal/domain"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	v1 "fibarium/go-kit/events/v1"
	"fibarium/go-kit/utils"
	"go.uber.org/zap"
)

func (s *Service) CreatePaymentInvoice(ctx context.Context, userID domain.UserID, shopItemID domain.ShopItemID) (domain.CreatePaymentInvoiceResponse, error) {
	var resp domain.CreatePaymentInvoiceResponse

	item, err := s.repo.GetShopItemByID(ctx, shopItemID)
	if err != nil {
		return resp, err
	}

	if item.Status != domain.ShopItemStatusActive {
		s.logger.Info("CreatePaymentInvoice: shop item with ID not found", zap.String("id", uuid.UUID(shopItemID).String()))
		return resp, domain.ErrEntityNotFound
	}

	if item.Currency.ActiveForPayments == false {
		s.logger.Info("CreatePaymentInvoice: currency deactivated for shop item with ID", zap.String("id", uuid.UUID(shopItemID).String()))
		return resp, ErrCurrencyNotFound
	}

	if item.CanBeStacked == false {
		if err := s.checkUserProductExist(ctx, userID, shopItemID); err != nil {
			return resp, err
		}
	}

	paymentID := uuid.New()
	payload := domain.PaymentPayload{
		PaymentID: domain.PaymentID(paymentID),
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return resp, err
	}

	paymentURL, err := s.botSvc.CreateInvoiceLink(ctx, &bot.CreateInvoiceLinkParams{
		Title:    item.Name,
		Currency: item.Currency.Symbol,
		Prices: []models.LabeledPrice{
			{
				Label:  item.Name,
				Amount: int(item.Price),
			},
		},
		Description: item.Description,
		Payload:     utils.Bytes2String(payloadBytes),
	})
	if err != nil {
		return resp, err
	}
	resp.Link = paymentURL

	err = s.repo.CreatePaymentInvoice(ctx, domain.CreatePaymentInvoiceRequest{
		PaymentID:     domain.PaymentID(paymentID),
		ShopItemID:    item.ID,
		CurrencyID:    item.Currency.ID,
		UserID:        userID,
		Price:         item.Price,
		PaymentLink:   paymentURL,
		PaymentMethod: domain.PaymentMethodTelegram,
	})
	if err != nil {
		return resp, err
	}

	return resp, nil
}

func (s *Service) CheckPaymentStatus(ctx context.Context, req domain.CheckPaymentStatusRequest) (domain.CheckPaymentStatusResponse, error) {
	var resp domain.CheckPaymentStatusResponse

	payload, err := GetPaymentPayload(req.Payload)
	if err != nil {
		return resp, err
	}

	data, err := s.repo.GetPaymentStatusByID(ctx, payload.PaymentID)
	if err != nil {
		return resp, err
	}
	resp.Status = data.PaymentStatus
	resp.ShopItemStatus = data.ShopItemStatus

	// TODO: check available_items > 0 and deadline_at is ok

	return resp, nil
}

func (s *Service) CreatePaymentSuccessful(ctx context.Context, req domain.CreatePaymentSuccessfulRequest) error {
	payment, err := s.repo.GetPaymentByID(ctx, req.ID)
	if err != nil {
		return err
	}

	if payment.Status != domain.PaymentStatusPending {
		return ErrPaymentAlreadyCompleted
	}

	if payment.ShopItem.Status != domain.ShopItemStatusActive {
		return ErrShopItemNotAvailable
	}

	tx, err := s.repo.GetConnection().BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			s.logger.Info("PaymentSuccessful: Rollback transaction with reason", zap.Error(err))
			_ = tx.Rollback(ctx)
		}
	}()

	err = s.repo.CreatePaymentSuccessful(ctx, tx, req)
	if err != nil {
		return err
	}

	switch payment.ShopItem.Category {
	default:
		return errors.New("invalid shop item category")
	case domain.ShopItemCategorySpinner:
		data := payment.ShopItem.Data.(domain.ShopItemSpinnerPayload)
		err = s.repo.BuySpinsFromShop(ctx, tx, payment.UserID, data.Count)
	}
	if err != nil {
		return err
	}

	if payment.ShopItem.CanBeStacked == false {
		err = s.repo.CreateUserProduct(ctx, tx, domain.CreateUserProductRequest{
			UserID:     payment.UserID,
			ShopItemID: payment.ShopItem.ID,
			Deadline:   nil,
		})
		if err != nil {
			return err
		}
	}

	err = s.publisherSvc.ReferralsRewardCreateSend(ctx, &v1.RewardForReferral{
		Identifier:   &v1.RewardForReferral_UserID{UserID: int64(payment.UserID)},
		RewardType:   uint32(domain.RewardTypeShopPayment),
		CurrencyType: uint32(payment.Currency.Type),
		Earned:       payment.Price,
	})
	if err != nil {
		s.logger.Info("CreatePaymentSuccessful: failed to buy reward for shop item", zap.Error(err))
	}

	return tx.Commit(ctx)
}

func GetPaymentPayload(payload []byte) (domain.PaymentPayload, error) {
	var data domain.PaymentPayload
	err := json.Unmarshal(payload, &data)
	if err != nil {
		return data, err
	}

	return data, err
}

func (s *Service) checkUserProductExist(ctx context.Context, userID domain.UserID, shopItemID domain.ShopItemID) error {
	userProduct, err := s.repo.GetUserProduct(ctx, userID, shopItemID)
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			return nil
		}

		return err
	}

	if userProduct.IsActive == false {
		return nil
	}

	if userProduct.DeadlineAt != nil && time.Now().UTC().After(*userProduct.DeadlineAt) {
		err = s.repo.UpdateUserProduct(ctx, domain.UpdateUserProductRequest{
			UserID:     userID,
			ShopItemID: shopItemID,
		})

		return err
	}

	return ErrProductAlreadyActivated
}
