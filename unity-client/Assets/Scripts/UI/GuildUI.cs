using DuelWorld.API;
using DuelWorld.Managers;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.UI
{
    public class GuildUI : MonoBehaviour
    {
        [Header("My Guild")]
        [SerializeField] private Text   myGuildText;
        [SerializeField] private Text   statusText;
        [SerializeField] private Button warBattleButton;
        [SerializeField] private Button donateButton;

        [Header("Create Guild")]
        [SerializeField] private InputField guildNameInput;
        [SerializeField] private InputField guildTagInput;
        [SerializeField] private Button     createGuildButton;

        private void Start()
        {
            warBattleButton.onClick.AddListener(OnWarBattle);
            donateButton.onClick.AddListener(OnDonate);
            createGuildButton.onClick.AddListener(OnCreateGuild);
            RefreshGuild();
        }

        public async void RefreshGuild()
        {
            try
            {
                var res = await ApiClient.Instance.Get<GuildResponse>("/guilds/me");
                var g = res.guild;
                myGuildText.text = $"{g.name} [{g.tag}]\nMembers: {g.member_count}/{g.max_members} | Pts: {g.guild_rank_points} | Vault: {g.vault_dp} DP";
            }
            catch
            {
                myGuildText.text = "Not in a guild yet.";
            }
        }

        private async void OnCreateGuild()
        {
            try
            {
                await ApiClient.Instance.Post<GuildResponse>("/guilds", new CreateGuildReq
                {
                    name = guildNameInput.text.Trim(),
                    tag = guildTagInput.text.Trim()
                });
                statusText.text = "Guild created!";
                RefreshGuild();
            }
            catch (System.Exception e) { statusText.text = $"Create failed: {e.Message}"; }
        }

        private async void OnDonate()
        {
            try
            {
                await ApiClient.Instance.Post<StatusResponse>("/guilds/vault/donate", new DonateVaultReq { amount_dp = 50 });
                await GameManager.Instance.RefreshWallet();
                statusText.text = "Donated 50 DP to Guild Vault!";
                RefreshGuild();
            }
            catch (System.Exception e) { statusText.text = $"Donate failed: {e.Message}"; }
        }

        private async void OnWarBattle()
        {
            try
            {
                var res = await ApiClient.Instance.Post<WarBattleResponse>("/guilds/war/battle", new { });
                var w = res.war_battle;
                statusText.text = $"Guild War {(w.won ? "VICTORY" : "DEFEAT")}! +{w.points_earned} pts, +{w.vault_bonus_dp} Vault DP";
                RefreshGuild();
            }
            catch (System.Exception e) { statusText.text = $"War battle failed: {e.Message}"; }
        }
    }
}
