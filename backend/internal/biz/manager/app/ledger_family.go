package app

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	familyInviteLifetime      = 5 * time.Minute
	familyApplicationLifetime = 24 * time.Hour
	familyInvitePrefix        = "ledger-family:"
)

// LedgerFamilyCase 负责家庭基础信息业务。
type LedgerFamilyCase struct {
	*biz.BaseCase
	tx         data.Transaction
	familyRepo *data.LedgerFamilyRepository
	memberRepo *data.LedgerFamilyMemberRepository
}

// NewLedgerFamilyCase 创建家庭基础信息业务实例。
func NewLedgerFamilyCase(baseCase *biz.BaseCase, tx data.Transaction, familyRepo *data.LedgerFamilyRepository, memberRepo *data.LedgerFamilyMemberRepository) *LedgerFamilyCase {
	return &LedgerFamilyCase{BaseCase: baseCase, tx: tx, familyRepo: familyRepo, memberRepo: memberRepo}
}

// GetFamily 查询当前家庭；待审申请不返回可用于访问家庭账本的家庭 ID。
func (c *LedgerFamilyCase) GetFamily(ctx context.Context, _ *appv1.GetLedgerFamilyRequest) (*appv1.GetLedgerFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var member *models.LedgerFamilyMember
	member, err = currentFamilyRelation(ctx, c.memberRepo, authInfo.TenantId, authInfo.UserId)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return new(appv1.GetLedgerFamilyResponse), nil
	}
	q := c.familyRepo.Query(ctx).LedgerFamily
	var family *models.LedgerFamily
	family, err = q.WithContext(ctx).Where(q.TenantID.Eq(authInfo.TenantId), q.ID.Eq(member.FamilyID)).First()
	if err != nil {
		return nil, err
	}
	if member.Status == memberPending {
		return &appv1.GetLedgerFamilyResponse{ApplicationId: member.ID, ApplicationVersion: member.ApplicationVersion, PendingFamilyName: family.Name}, nil
	}
	m := c.memberRepo.Query(ctx).LedgerFamilyMember
	var count int64
	count, err = m.WithContext(ctx).Where(m.TenantID.Eq(authInfo.TenantId), m.FamilyID.Eq(family.ID), m.Status.Eq(memberActive)).Count()
	if err != nil {
		return nil, err
	}
	return &appv1.GetLedgerFamilyResponse{FamilyId: family.ID, Name: family.Name, Status: family.Status, MemberCount: int32(count), Role: member.Role}, nil
}

// CreateFamily 在同一事务内初始化家庭签名密钥和创建者关系。
func (c *LedgerFamilyCase) CreateFamily(ctx context.Context, req *appv1.CreateLedgerFamilyRequest) (*appv1.CreateLedgerFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	if strings.TrimSpace(req.GetFamily().GetName()) == "" {
		return nil, errorsx.InvalidArgument("家庭名称不能为空")
	}
	var key [32]byte
	if _, err = rand.Read(key[:]); err != nil {
		return nil, fmt.Errorf("初始化家庭邀请密钥: %w", err)
	}
	userID, tenantID := authInfo.UserId, authInfo.TenantId
	now := timeNow()
	family := &models.LedgerFamily{TenantID: tenantID, Name: req.GetFamily().GetName(), Status: ledgerStatusActive, InviteKey: base64.RawURLEncoding.EncodeToString(key[:]), CreatedBy: userID, UpdatedBy: userID, CreatedAt: now, UpdatedAt: now}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var current *models.LedgerFamilyMember
		current, err = currentFamilyRelation(ctx, c.memberRepo, tenantID, userID)
		if err != nil {
			return err
		}
		if current != nil {
			return errorsx.Conflict("已加入家庭或有待审批申请")
		}
		if err = c.familyRepo.Create(ctx, family); err != nil {
			return err
		}
		return c.memberRepo.Create(ctx, &models.LedgerFamilyMember{TenantID: tenantID, FamilyID: family.ID, UserID: userID, OccupiedUserID: userID, Role: familyOwner, Status: memberActive, JoinedAt: &now, CreatedBy: userID, UpdatedBy: userID, CreatedAt: now, UpdatedAt: now})
	})
	if errorsx.IsDuplicateKey(err) {
		return nil, errorsx.Conflict("已加入家庭或有待审批申请")
	}
	if err != nil {
		return nil, err
	}
	return &appv1.CreateLedgerFamilyResponse{FamilyId: family.ID, Name: family.Name, Status: family.Status}, nil
}

// RenameFamily 仅允许创建者修改当前家庭的名称。
func (c *LedgerFamilyCase) RenameFamily(ctx context.Context, req *appv1.RenameLedgerFamilyRequest) (*appv1.RenameLedgerFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	name := req.GetFamily().GetName()
	if strings.TrimSpace(name) == "" {
		return nil, errorsx.InvalidArgument("家庭名称不能为空")
	}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var family *models.LedgerFamily
		family, err = lockOwnedFamily(ctx, c.familyRepo, c.memberRepo, authInfo.TenantId, authInfo.UserId)
		if err != nil {
			return err
		}
		if family.ID != req.GetFamilyId() {
			return errorsx.Conflict("家庭不可用")
		}
		q := c.familyRepo.Query(ctx).LedgerFamily
		_, err = q.WithContext(ctx).Where(q.TenantID.Eq(authInfo.TenantId), q.ID.Eq(family.ID)).UpdateSimple(
			q.Name.Value(name), q.UpdatedBy.Value(authInfo.UserId), q.UpdatedAt.Value(timeNow()),
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return new(appv1.RenameLedgerFamilyResponse), nil
}

// DissolveFamily 归档指定家庭，撤销共享并释放所有在册成员和待审申请的占位，保留个人流水。
func (c *LedgerFamilyCase) DissolveFamily(ctx context.Context, req *appv1.DissolveLedgerFamilyRequest) (*appv1.DissolveLedgerFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	tenantID, userID := authInfo.TenantId, authInfo.UserId
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var family *models.LedgerFamily
		family, err = lockOwnedFamily(ctx, c.familyRepo, c.memberRepo, tenantID, userID)
		if err != nil {
			return err
		}
		// 防止旧页面的确认操作误解散后来创建的家庭。
		if family.ID != req.GetFamilyId() {
			return errorsx.Conflict("家庭不可用")
		}
		now := timeNow()
		q := c.familyRepo.Query(ctx).LedgerFamily
		_, err = q.WithContext(ctx).Where(q.TenantID.Eq(tenantID), q.ID.Eq(family.ID)).UpdateSimple(
			q.Status.Value(ledgerStatusArchived), q.InviteExpiresAt.Null(), q.UpdatedBy.Value(userID), q.UpdatedAt.Value(now),
		)
		if err != nil {
			return err
		}
		m := c.memberRepo.Query(ctx).LedgerFamilyMember
		_, err = m.WithContext(ctx).Where(m.TenantID.Eq(tenantID), m.FamilyID.Eq(family.ID), m.Status.Eq(memberActive)).UpdateSimple(
			m.Status.Value(memberRevoked), m.OccupiedUserID.Null(), m.LeftAt.Value(now), m.UpdatedBy.Value(userID), m.UpdatedAt.Value(now),
		)
		if err != nil {
			return err
		}
		_, err = m.WithContext(ctx).Where(m.TenantID.Eq(tenantID), m.FamilyID.Eq(family.ID), m.Status.Eq(memberPending)).UpdateSimple(
			m.Status.Value(memberExpired), m.OccupiedUserID.Null(), m.UpdatedBy.Value(userID), m.UpdatedAt.Value(now),
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return new(appv1.DissolveLedgerFamilyResponse), nil
}

// GetInviteQr 仅向有效创建者签发二维码，重复打开复用当前版本。
func (c *LedgerFamilyCase) GetInviteQr(ctx context.Context, req *appv1.GetInviteQrRequest) (*appv1.GetInviteQrResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var response *appv1.GetInviteQrResponse
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var family *models.LedgerFamily
		family, err = lockOwnedFamily(ctx, c.familyRepo, c.memberRepo, authInfo.TenantId, authInfo.UserId)
		if err != nil {
			return err
		}
		now := timeNow()
		if req.GetRefresh() || family.InviteExpiresAt == nil || !family.InviteExpiresAt.After(now) {
			expires := now.Add(familyInviteLifetime).Truncate(time.Millisecond)
			family.InviteVersion++
			family.InviteExpiresAt = &expires
			q := c.familyRepo.Query(ctx).LedgerFamily
			_, err = q.WithContext(ctx).Where(q.ID.Eq(family.ID), q.TenantID.Eq(authInfo.TenantId)).UpdateSimple(q.InviteVersion.Value(family.InviteVersion), q.InviteExpiresAt.Value(expires))
			if err != nil {
				return err
			}
		}
		response = &appv1.GetInviteQrResponse{Token: familyInviteToken(family), ExpiresAt: formatLedgerTime(*family.InviteExpiresAt), ValidSeconds: int32(math.Ceil(family.InviteExpiresAt.Sub(now).Seconds()))}
		return nil
	})
	return response, err
}

// PreviewFamily 验证邀请后只展示家庭名称和创建者昵称，不创建成员关系。
func (c *LedgerFamilyCase) PreviewFamily(ctx context.Context, req *appv1.PreviewFamilyRequest) (*appv1.PreviewFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var family *models.LedgerFamily
	family, err = verifyFamilyInvite(ctx, c.familyRepo, c.memberRepo, authInfo.TenantId, req.GetToken(), false)
	if err != nil {
		return nil, err
	}
	var names map[int64]string
	names, err = familyDisplayNames(ctx, c.memberRepo, authInfo.TenantId, []int64{family.CreatedBy})
	if err != nil {
		return nil, err
	}
	return &appv1.PreviewFamilyResponse{Name: family.Name, OwnerName: names[family.CreatedBy]}, nil
}

// lockOwnedFamily 核实当前关系的创建者权限并锁住家庭，串行化创建者操作和邀请核销。
func lockOwnedFamily(ctx context.Context, families *data.LedgerFamilyRepository, members *data.LedgerFamilyMemberRepository, tenantID, userID int64) (*models.LedgerFamily, error) {
	owner, err := currentFamilyRelation(ctx, members, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if owner == nil || owner.Status != memberActive || owner.Role != familyOwner {
		return nil, errorsx.PermissionDenied("仅家庭创建者可以操作")
	}
	q := families.Query(ctx).LedgerFamily
	var family *models.LedgerFamily
	family, err = q.WithContext(ctx).Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Where(q.ID.Eq(owner.FamilyID), q.TenantID.Eq(tenantID), q.CreatedBy.Eq(userID), q.Status.Eq(ledgerStatusActive)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorsx.PermissionDenied("家庭不可用")
	}
	return family, err
}

// verifyFamilyInvite 申请时锁定家庭并重新验码，预览不占用名额。
func verifyFamilyInvite(ctx context.Context, families *data.LedgerFamilyRepository, members *data.LedgerFamilyMemberRepository, tenantID int64, token string, lock bool) (*models.LedgerFamily, error) {
	payload, ok := strings.CutPrefix(token, familyInvitePrefix)
	id, signature, found := strings.Cut(payload, ":")
	if !ok || !found || len(signature) != 43 {
		return nil, errorsx.InvalidArgument("家庭二维码无效或已失效")
	}
	familyID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || familyID <= 0 {
		return nil, errorsx.InvalidArgument("家庭二维码无效或已失效")
	}
	q := families.Query(ctx).LedgerFamily
	query := q.WithContext(ctx).Where(q.ID.Eq(familyID), q.TenantID.Eq(tenantID), q.Status.Eq(ledgerStatusActive))
	if lock {
		query = query.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate})
	}
	var family *models.LedgerFamily
	family, err = query.First()
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if family == nil || family.InviteKey == "" || family.InviteExpiresAt == nil || !family.InviteExpiresAt.After(timeNow()) || !hmac.Equal([]byte(familyInviteToken(family)), []byte(token)) {
		return nil, errorsx.InvalidArgument("家庭二维码无效或已失效")
	}
	m := members.Query(ctx).LedgerFamilyMember
	_, err = m.WithContext(ctx).Where(m.TenantID.Eq(tenantID), m.FamilyID.Eq(familyID), m.UserID.Eq(family.CreatedBy), m.Role.Eq(familyOwner), m.Status.Eq(memberActive)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorsx.InvalidArgument("家庭二维码无效或已失效")
	}
	return family, err
}

// familyInviteToken 将签名绑定到租户、家庭和当前版本，二维码不携带密钥。
func familyInviteToken(family *models.LedgerFamily) string {
	mac := hmac.New(sha256.New, []byte(family.InviteKey))
	// hash.Hash 的 Write 契约保证写入全部字节且不返回错误。
	_, _ = fmt.Fprintf(mac, "%d:%d:%d:%d", family.TenantID, family.ID, family.InviteVersion, family.InviteExpiresAt.UnixMilli())
	return familyInvitePrefix + strconv.FormatInt(family.ID, 10) + ":" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// findCurrentLedgerFamily 只允许当前正式成员访问所属租户的家庭账本。
func findCurrentLedgerFamily(ctx context.Context, familyRepo *data.LedgerFamilyRepository, memberRepo *data.LedgerFamilyMemberRepository, userID int64, tenantID int64) (*models.LedgerFamily, error) {
	member, err := currentFamilyRelation(ctx, memberRepo, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if member == nil || member.Status != memberActive {
		return nil, errorsx.ResourceNotFound("当前用户尚未加入家庭")
	}
	q := familyRepo.Query(ctx).LedgerFamily
	return q.WithContext(ctx).Where(q.TenantID.Eq(tenantID), q.ID.Eq(member.FamilyID)).First()
}
