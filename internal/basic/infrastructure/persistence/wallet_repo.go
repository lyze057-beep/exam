package persistence

import (
	"6/work/exam/internal/basic/domain"
	"context"

	"gorm.io/gorm"
)

// WalletRepo 钱包仓储实现
type WalletRepo struct {
	db *gorm.DB
}

// NewWalletRepo 创建钱包仓储
func NewWalletRepo(db *gorm.DB) *WalletRepo {
	return &WalletRepo{db: db}
}

// GetByID 根据ID获取钱包
func (r *WalletRepo) GetByID(ctx context.Context, id int64) (*domain.Wallet, error) {
	var wallet domain.Wallet
	if err := r.db.WithContext(ctx).First(&wallet, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet, nil
}

// GetByUserID 根据用户ID获取钱包
func (r *WalletRepo) GetByUserID(ctx context.Context, userID int64, userType domain.WalletType) (*domain.Wallet, error) {
	var wallet domain.Wallet
	if err := r.db.WithContext(ctx).Where("user_id = ? AND user_type = ?", userID, userType).First(&wallet).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet, nil
}

// Save 保存钱包
func (r *WalletRepo) Save(ctx context.Context, wallet *domain.Wallet) error {
	return r.db.WithContext(ctx).Create(wallet).Error
}

// Update 更新钱包
func (r *WalletRepo) Update(ctx context.Context, wallet *domain.Wallet) error {
	return r.db.WithContext(ctx).Save(wallet).Error
}

// UpdateBalance 更新余额（原子操作）
func (r *WalletRepo) UpdateBalance(ctx context.Context, walletID int64, delta int64) error {
	return r.db.WithContext(ctx).Model(&domain.Wallet{}).
		Where("id = ?", walletID).
		UpdateColumn("balance", gorm.Expr("balance + ?", delta)).
		Error
}

// GetTransactionByID 根据ID获取交易记录
func (r *WalletRepo) GetTransactionByID(ctx context.Context, id int64) (*domain.WalletTransaction, error) {
	var trans domain.WalletTransaction
	if err := r.db.WithContext(ctx).First(&trans, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, err
	}
	return &trans, nil
}

// GetTransactionsByWalletID 获取钱包的交易记录
func (r *WalletRepo) GetTransactionsByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*domain.WalletTransaction, error) {
	var transactions []*domain.WalletTransaction
	if err := r.db.WithContext(ctx).
		Where("wallet_id = ?", walletID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetTransactionsByUserID 获取用户的交易记录
func (r *WalletRepo) GetTransactionsByUserID(ctx context.Context, userID int64, userType domain.WalletType, offset, limit int) ([]*domain.WalletTransaction, error) {
	var transactions []*domain.WalletTransaction
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&transactions).Error; err != nil {
		return nil, err
	}
	return transactions, nil
}

// SaveTransaction 保存交易记录
func (r *WalletRepo) SaveTransaction(ctx context.Context, trans *domain.WalletTransaction) error {
	return r.db.WithContext(ctx).Create(trans).Error
}

// UpdateTransaction 更新交易记录
func (r *WalletRepo) UpdateTransaction(ctx context.Context, trans *domain.WalletTransaction) error {
	return r.db.WithContext(ctx).Save(trans).Error
}

// GetWithdrawalByID 根据ID获取提现申请
func (r *WalletRepo) GetWithdrawalByID(ctx context.Context, id int64) (*domain.WithdrawalRequest, error) {
	var withdrawal domain.WithdrawalRequest
	if err := r.db.WithContext(ctx).First(&withdrawal, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrWithdrawalNotFound
		}
		return nil, err
	}
	return &withdrawal, nil
}

// GetWithdrawalsByWalletID 获取钱包的提现记录
func (r *WalletRepo) GetWithdrawalsByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*domain.WithdrawalRequest, error) {
	var withdrawals []*domain.WithdrawalRequest
	if err := r.db.WithContext(ctx).
		Where("wallet_id = ?", walletID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&withdrawals).Error; err != nil {
		return nil, err
	}
	return withdrawals, nil
}

// SaveWithdrawal 保存提现申请
func (r *WalletRepo) SaveWithdrawal(ctx context.Context, withdrawal *domain.WithdrawalRequest) error {
	return r.db.WithContext(ctx).Create(withdrawal).Error
}

// UpdateWithdrawal 更新提现申请
func (r *WalletRepo) UpdateWithdrawal(ctx context.Context, withdrawal *domain.WithdrawalRequest) error {
	return r.db.WithContext(ctx).Save(withdrawal).Error
}
