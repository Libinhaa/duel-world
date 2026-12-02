using System;
using System.Collections;
using DuelWorld.API;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.UI
{
    [Serializable]
    public class HUDSnapshot
    {
        public string account_id, username, rank_tier, active_farm_zone, active_deck_name, active_deck_strategy, guild_tag, duel_pass_tier;
        public long   duelist_id, duelist_xp, xp_to_next_level, total_wins, total_losses;
        public long   duel_points, soul_crystals, card_dust, card_fragments, shadow_essence, rmt_usd_cents;
        public int    duelist_level, rank_division, rank_points, stamina_current, stamina_max, quests_ready_count, total_cards_owned;
        public float  active_farm_speed;
    }

    /// <summary>
    /// Persistent Millennium Duelist HUD wired to GET /api/v1/me/hud.
    /// </summary>
    public class DuelistHUD : MonoBehaviour
    {
        [Header("Profile & Rank")]
        [SerializeField] private Text   usernameText;
        [SerializeField] private Text   levelBadgeText;
        [SerializeField] private Slider xpBar;
        [SerializeField] private Text   rankText;

        [Header("Currencies")]
        [SerializeField] private Text   dpText;
        [SerializeField] private Text   scText;
        [SerializeField] private Text   dustText;
        [SerializeField] private Text   rmtUsdText;

        [Header("Stamina & Dock")]
        [SerializeField] private Slider staminaBar;
        [SerializeField] private Text   staminaText;
        [SerializeField] private Text   farmDockText;
        [SerializeField] private Text   questsBadgeText;

        private void OnEnable()
        {
            StartCoroutine(RefreshLoop());
        }

        private IEnumerator RefreshLoop()
        {
            while (true)
            {
                if (ApiClient.Instance != null && ApiClient.Instance.IsAuthenticated)
                    _ = RefreshHUD();
                yield return new WaitForSeconds(30f);
            }
        }

        public async System.Threading.Tasks.Task RefreshHUD()
        {
            try
            {
                var h = await ApiClient.Instance.Get<HUDSnapshot>("/me/hud");
                usernameText.text = string.IsNullOrEmpty(h.guild_tag)
                    ? $"{h.username} #{h.duelist_id}"
                    : $"[{h.guild_tag}] {h.username} #{h.duelist_id}";
                levelBadgeText.text = h.duelist_level.ToString();
                if (xpBar != null) xpBar.value = h.xp_to_next_level > 0 ? (float)h.duelist_xp / h.xp_to_next_level : 0f;
                rankText.text = $"{h.rank_tier} Div {h.rank_division} ({h.rank_points} RP)";

                dpText.text = $"{h.duel_points:N0} DP";
                scText.text = $"{h.soul_crystals:N0} SC";
                dustText.text = $"{h.card_dust:N0} Dust";
                rmtUsdText.text = $"${h.rmt_usd_cents / 100f:F2}";

                if (staminaBar != null) staminaBar.value = h.stamina_max > 0 ? (float)h.stamina_current / h.stamina_max : 1f;
                staminaText.text = $"{h.stamina_current}/{h.stamina_max}";
                farmDockText.text = string.IsNullOrEmpty(h.active_farm_zone)
                    ? "Farm: Inactive"
                    : $"{h.active_farm_zone} ({h.active_farm_speed:F1}x)";
                questsBadgeText.text = $"Quests: {h.quests_ready_count}";
            }
            catch (Exception e)
            {
                Debug.LogWarning($"HUD refresh failed: {e.Message}");
            }
        }
    }
}
