using System;

namespace DuelWorld.API
{
    [Serializable] public class AuthResponse   { public string token, account_id, username; public long duelist_id; }
    [Serializable] public class RegisterReq   { public string username, email, password; }
    [Serializable] public class LoginReq      { public string email, password; }
    [Serializable] public class StartFarmReq  { public int zone_id, subzone_id; }

    [Serializable]
    public class Card
    {
        public long   id;
        public string name, type, desc, race, attribute, archetype, ban_status;
        public string image_url, image_url_small;
        public int    atk, def, level;
    }

    [Serializable]
    public class FarmZone
    {
        public int    id, tier, unlock_level;
        public string slug, name, story_arc, drop_pool_min_rarity;
        public float  base_speed;
    }

    [Serializable]
    public class FarmReward
    {
        public long   duel_points, card_dust, card_fragments, shadow_essence;
        public long[] cards_dropped;
        public float  hours_elapsed;
    }

    [Serializable]
    public class Wallet
    {
        public long duel_points, soul_crystals, card_dust, card_fragments, shadow_essence;
    }

    [Serializable] public class ZonesResponse         { public FarmZone[] zones; }
    [Serializable] public class FarmCollectResponse   { public FarmReward reward; }
    [Serializable] public class FarmStartResponse     { public FarmSession session; }

    [Serializable]
    public class FarmSession
    {
        public string id, account_id;
        public int    zone_id;
        public float  speed_multiplier;
        public bool   is_active;
    }

    // Market models
    [Serializable]
    public class MarketListing
    {
        public string id, seller_id, seller_name, card_name, card_type, card_image, mode, status;
        public long   card_id, price_dp;
        public int    quantity;
        public bool   is_rmt;
    }

    [Serializable] public class CreateListingReq { public long card_id; public int quantity; public string mode; public long price_dp; }
    [Serializable] public class MarketListResponse { public MarketListing[] listings; }
    [Serializable] public class StatusResponse     { public string status; }

    // Trade models
    [Serializable] public class TradeCardInput { public long card_id; public int quantity; }
    [Serializable] public class InitiateTradeReq { public string receiver_id; public TradeCardInput[] offered_cards; public TradeCardInput[] requested_cards; }

    [Serializable]
    public class Trade
    {
        public string id, initiator_id, receiver_id, status;
        public bool   initiator_confirmed, receiver_confirmed;
        public long   tax_dp;
    }

    [Serializable] public class TradeListResponse { public Trade[] trades; }
    [Serializable] public class TradeResponse     { public Trade trade; }

    // Auto-Duel models
    [Serializable] public class StartDuelReq { public int zone_id, subzone_id; public string deck_id; }

    [Serializable]
    public class DuelEvent
    {
        public int    turn, damage;
        public string actor, action, card, details;
    }

    [Serializable]
    public class DuelResult
    {
        public string      duel_id, opponent_name;
        public bool        player_won;
        public int         turns_played, player_lp_left, opponent_lp_left, new_duelist_level;
        public long        xp_awarded, dp_awarded;
        public DuelEvent[] events;
    }

    [Serializable] public class DuelResponse { public DuelResult duel; }

    // Phase 2: PvP & King of Games models
    [Serializable]
    public class PvPMatchResult
    {
        public string duel_id, opponent_name, new_rank_tier;
        public bool   player_won;
        public int    turns_played, player_lp_left, opponent_lp_left, rank_points_delta, new_rank_points, new_rank_division;
        public long   dp_awarded;
    }

    [Serializable]
    public class LeaderboardEntry
    {
        public int    position, rank_points;
        public string account_id, username, rank_tier;
    }

    [Serializable]
    public class RankInfo
    {
        public string rank_tier, peak_rank_tier;
        public int    rank_division, rank_points;
        public long   total_wins, total_losses;
    }

    [Serializable] public class PvPMatchResponse    { public PvPMatchResult match; }
    [Serializable] public class LeaderboardResponse { public int season; public LeaderboardEntry[] leaderboard; }

    // Phase 2: Guild models
    [Serializable]
    public class GuildInfo
    {
        public string id, name, tag, leader_id;
        public long   guild_rank_points, vault_dp;
        public int    max_members, member_count;
    }

    [Serializable] public class CreateGuildReq     { public string name, tag; }
    [Serializable] public class DonateVaultReq     { public long amount_dp; }
    [Serializable] public class GuildResponse      { public GuildInfo guild; }
    [Serializable] public class GuildListResponse  { public GuildInfo[] guilds; }
    [Serializable] public class WarBattleResult    { public string guild_id; public bool won; public int points_earned; public long vault_bonus_dp; }
    [Serializable] public class WarBattleResponse  { public WarBattleResult war_battle; }

    // Phase 3: RMT & Store / Duel Pass models
    [Serializable]
    public class RMTListing
    {
        public string id, seller_id, seller_name, card_name, card_image, status;
        public long   card_id, price_usd_cents;
        public int    quantity;
    }

    [Serializable]
    public class RMTWallet
    {
        public string account_id;
        public long   available_usd_cents, pending_usd_cents, monthly_sales_usd_cents;
        public bool   kyc_verified, kyc_required;
    }

    [Serializable] public class CreateRMTListingReq { public long card_id, price_usd_cents; public int quantity; }
    [Serializable] public class PayoutReq           { public long amount_usd_cents; }
    [Serializable] public class RMTListResponse     { public RMTListing[] listings; }
    [Serializable] public class RMTOrder            { public string id, status; public long gross_usd_cents, platform_fee_cents, seller_net_cents; }
    [Serializable] public class RMTOrderResponse    { public RMTOrder order; }
    [Serializable] public class PayoutResponse      { public string payout_id, status; }

    [Serializable] public class SpendSCReq          { public string item_code; }
    [Serializable] public class SpendSCResponse     { public int soul_crystals; public string effect; }
    [Serializable] public class DailyBonusResponse  { public int claimed_sc, soul_crystals; }
    [Serializable] public class SubscribePassReq    { public string tier; }
    [Serializable] public class DuelPassStatus      { public int season, xp, tier_reached; public string tier; }
    [Serializable] public class DuelPassResponse    { public DuelPassStatus duel_pass; public int soul_crystals; }
}
