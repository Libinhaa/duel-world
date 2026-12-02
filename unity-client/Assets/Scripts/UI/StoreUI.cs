using DuelWorld.API;
using DuelWorld.Managers;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.UI
{
    public class StoreUI : MonoBehaviour
    {
        [Header("UI")]
        [SerializeField] private Text   duelPassText;
        [SerializeField] private Text   statusText;
        [SerializeField] private Button dailyBonusButton;
        [SerializeField] private Button staminaRefillButton;
        [SerializeField] private Button farmSpeedBoostButton;
        [SerializeField] private Button goldPassButton;
        [SerializeField] private Button shadowPassButton;

        private void Start()
        {
            dailyBonusButton.onClick.AddListener(OnClaimDailyBonus);
            staminaRefillButton.onClick.AddListener(() => SpendSC("stamina_refill"));
            farmSpeedBoostButton.onClick.AddListener(() => SpendSC("farm_speed_2x_1h"));
            goldPassButton.onClick.AddListener(() => SubscribePass("gold"));
            shadowPassButton.onClick.AddListener(() => SubscribePass("shadow"));
            RefreshPass();
        }

        public async void RefreshPass()
        {
            try
            {
                var p = await ApiClient.Instance.Get<DuelPassStatus>("/pass/status");
                duelPassText.text = $"Season {p.season} — {p.tier.ToUpper()} Pass (Tier {p.tier_reached})";
            }
            catch (System.Exception e) { statusText.text = $"Pass error: {e.Message}"; }
        }

        private async void OnClaimDailyBonus()
        {
            try
            {
                var res = await ApiClient.Instance.Post<DailyBonusResponse>("/store/daily-bonus", new { });
                statusText.text = $"Claimed +{res.claimed_sc} SC! Balance: {res.soul_crystals} SC";
                await GameManager.Instance.RefreshWallet();
            }
            catch (System.Exception e) { statusText.text = e.Message; }
        }

        private async void SpendSC(string itemCode)
        {
            try
            {
                var res = await ApiClient.Instance.Post<SpendSCResponse>("/store/spend", new SpendSCReq { item_code = itemCode });
                statusText.text = $"{res.effect} ({res.soul_crystals} SC left)";
                await GameManager.Instance.RefreshWallet();
            }
            catch (System.Exception e) { statusText.text = e.Message; }
        }

        private async void SubscribePass(string tier)
        {
            try
            {
                var res = await ApiClient.Instance.Post<DuelPassResponse>("/pass/subscribe", new SubscribePassReq { tier = tier });
                statusText.text = $"{res.duel_pass.tier.ToUpper()} Pass activated! Balance: {res.soul_crystals} SC";
                await GameManager.Instance.RefreshWallet();
                RefreshPass();
            }
            catch (System.Exception e) { statusText.text = e.Message; }
        }
    }
}
