package api

import (
	"context"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"predictmarket/internal/bindings"
	"predictmarket/internal/store"
)

type walletView struct {
	Owner                string        `json:"owner"`
	Account              string        `json:"account"`
	Deployed             bool          `json:"deployed"`
	Nonce                string        `json:"nonce"`
	SigningDomain        signingDomain `json:"signingDomain"`
	SponsorshipAvailable bool          `json:"sponsorshipAvailable"`
	Relayers             []string      `json:"relayers"`
}

func (s *Server) walletAt(opts *bind.CallOpts, owner string) (walletView, error) {
	ownerAddress := common.HexToAddress(owner)
	address, err := s.chainAPI.factory.AccountAddress(opts, ownerAddress)
	if err != nil {
		return walletView{}, err
	}
	deployedOwner, err := s.chainAPI.factory.OwnerOf(opts, address)
	if err != nil {
		return walletView{}, err
	}
	wallet := walletView{Owner: owner, Account: strings.ToLower(address.Hex()), Nonce: "0",
		Deployed: deployedOwner == ownerAddress, Relayers: []string{}}
	wallet.SigningDomain = signingDomain{"PredictMarket Smart Account", "1", s.manifest.ChainID, wallet.Account}
	if s.config.RelayerAddress != "" {
		wallet.Relayers = append(wallet.Relayers, s.config.RelayerAddress)
	}
	if wallet.Deployed {
		account, err := bindings.NewSmartAccountCaller(address, s.chain)
		if err != nil {
			return wallet, err
		}
		nonce, err := account.RelayNonce(opts)
		if err != nil {
			return wallet, err
		}
		wallet.Nonce = nonce.String()
	}
	return wallet, nil
}

func (s *Server) walletInfo(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	info, err := s.session(ctx, r)
	if err != nil {
		return err
	}
	head, _, err := s.liveAnchor(ctx)
	if err != nil {
		return err
	}
	wallet, err := s.walletAt(head.opts(ctx), info.Wallet)
	if err != nil {
		return err
	}
	wallet.SponsorshipAvailable, err = s.hasSponsorship(ctx, s.db.Pool, head, info.Wallet)
	if err != nil {
		return err
	}
	respond(w, http.StatusOK, wallet)
	return nil
}

type position struct {
	MarketID          string `json:"marketId"`
	EventID           string `json:"eventId"`
	EventTitle        string `json:"eventTitle"`
	OutcomeLabel      string `json:"outcomeLabel"`
	YesShares         string `json:"yesShares"`
	NoShares          string `json:"noShares"`
	ReservedYesShares string `json:"reservedYesShares"`
	ReservedNoShares  string `json:"reservedNoShares"`
	Redeemable        bool   `json:"redeemable"`
}

type accountPositions struct {
	Account            string     `json:"account"`
	AccountKind        string     `json:"accountKind"`
	Collateral         string     `json:"collateral"`
	CollateralToken    string     `json:"collateralToken"`
	ReservedCollateral string     `json:"reservedCollateral"`
	Positions          []position `json:"positions"`
}

type assetKey struct{ contract, token string }

func (s *Server) positions(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	info, err := s.session(ctx, r)
	if err != nil {
		return err
	}
	tx, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	a, err := s.confirmed(ctx, tx)
	if err != nil {
		return err
	}
	items, err := s.marketRows(ctx, tx, a, "")
	if err != nil {
		return err
	}
	now, err := s.viewTime(ctx, a)
	if err != nil {
		return err
	}
	account, err := s.chainAPI.factory.AccountAddress(a.opts(ctx), common.HexToAddress(info.Wallet))
	if err != nil {
		return err
	}
	result := []accountPositions{}
	for _, account := range []struct{ address, kind string }{{info.Wallet, "EOA"}, {strings.ToLower(account.Hex()), "SMART_ACCOUNT"}} {
		view, err := s.readPositions(ctx, tx, a, items, now, account.address, account.kind)
		if err != nil {
			return err
		}
		result = append(result, view)
	}
	if err := s.checkAnchor(ctx, a); err != nil {
		return err
	}
	respond(w, http.StatusOK, result)
	return nil
}

func (s *Server) readPositions(ctx context.Context, q store.Querier, a anchor, items []market, now time.Time, account, kind string) (accountPositions, error) {
	opts := a.opts(ctx)
	addr := common.HexToAddress(account)
	balance, err := s.chainAPI.collateral.BalanceOf(opts, addr)
	if err != nil {
		return accountPositions{}, err
	}
	rows, err := q.Query(ctx, `SELECT asset, token_id, sum(reserved)::text FROM api_orders
		WHERE account=$1 AND reserved>0 GROUP BY asset, token_id`, account)
	if err != nil {
		return accountPositions{}, err
	}
	reserved := map[assetKey]string{}
	for rows.Next() {
		var asset assetKey
		var amount string
		if err := rows.Scan(&asset.contract, &asset.token, &amount); err != nil {
			rows.Close()
			return accountPositions{}, err
		}
		reserved[asset] = amount
	}
	if err := rows.Err(); err != nil {
		return accountPositions{}, err
	}
	held := func(contract, token string) string {
		if value := reserved[assetKey{contract, token}]; value != "" {
			return value
		}
		return "0"
	}
	collateral := s.chainAPI.profiles[binaryKind].TradeCollateral
	result := accountPositions{Account: account, AccountKind: kind, Collateral: balance.String(),
		CollateralToken: collateral, ReservedCollateral: held(collateral, ""), Positions: []position{}}
	for _, profile := range []string{binaryKind, negRiskKind} {
		var markets []market
		var owners []common.Address
		var tokens []*big.Int
		for _, m := range items {
			if m.Kind == profile {
				yes, _ := uint256(m.YesTokenID)
				no, _ := uint256(m.NoTokenID)
				markets = append(markets, m)
				owners = append(owners, addr, addr)
				tokens = append(tokens, yes, no)
			}
		}
		if len(markets) == 0 {
			continue
		}
		balances, err := s.chainAPI.ctf[profile].BalanceOfBatch(opts, owners, tokens)
		if err != nil {
			return accountPositions{}, err
		}
		for i, m := range markets {
			yes, no := balances[2*i], balances[2*i+1]
			yesHeld, noHeld := held(m.CTF, m.YesTokenID), held(m.CTF, m.NoTokenID)
			if yes.Sign() == 0 && no.Sign() == 0 && yesHeld == "0" && noHeld == "0" {
				continue
			}
			m, event, err := s.describeMarket(ctx, a, m, now)
			if err != nil {
				return accountPositions{}, err
			}
			redeemable := m.Resolution.Phase == "RESOLVED" &&
				((yes.Sign() > 0 && m.Resolution.YesPayout != "0") || (no.Sign() > 0 && m.Resolution.NoPayout != "0"))
			result.Positions = append(result.Positions, position{
				MarketID: m.MarketID, EventID: m.EventID, EventTitle: event.Title, OutcomeLabel: m.OutcomeLabel,
				YesShares: yes.String(), NoShares: no.String(), ReservedYesShares: yesHeld, ReservedNoShares: noHeld, Redeemable: redeemable,
			})
		}
	}
	return result, nil
}
