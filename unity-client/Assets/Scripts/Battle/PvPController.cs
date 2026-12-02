using System.Text;
using DuelWorld.API;
using DuelWorld.Managers;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.Battle
{
    public class PvPController : MonoBehaviour
    {
        [Header("UI")]
        [SerializeField] private Text   rankSummaryText;
        [SerializeField] private Text   matchResultText;
        [SerializeField] private Text   leaderboardText;
        [SerializeField] private Button findMatchButton;
        [SerializeField] private Button refreshLeaderboardButton;

        private bool _busy;

        private void Start()
        {
            findMatchButton.onClick.AddListener(OnPlayMatch);
            refreshLeaderboardButton.onClick.AddListener(RefreshAll);
            RefreshAll();
        }

        public async void RefreshAll()
        {
            try
            {
                var rank = await ApiClient.Instance.Get<RankInfo>("/pvp/rank");
                rankSummaryText.text = $"{rank.rank_tier} Div {rank.rank_division} — {rank.rank_points} RP ({rank.total_wins}W / {rank.total_losses}L)";

                var lb = await ApiClient.Instance.Get<LeaderboardResponse>("/pvp/leaderboard?limit=20");
                var sb = new StringBuilder();
                if (lb.leaderboard != null)
                {
                    foreach (var e in lb.leaderboard)
                        sb.AppendLine($"#{e.position}  {e.username} — {e.rank_tier} ({e.rank_points} RP)");
                }
                leaderboardText.text = sb.Length > 0 ? sb.ToString() : "No ranked duelists yet.";
            }
            catch (System.Exception e)
            {
                matchResultText.text = $"PvP load error: {e.Message}";
            }
        }

        private async void OnPlayMatch()
        {
            if (_busy) return;
            _busy = true;
            findMatchButton.interactable = false;
            try
            {
                var res = await ApiClient.Instance.Post<PvPMatchResponse>("/pvp/match", new { });
                var m = res.match;
                var sign = m.rank_points_delta >= 0 ? "+" : "";
                matchResultText.text =
                    $"{(m.player_won ? "VICTORY" : "DEFEAT")} vs {m.opponent_name} ({m.turns_played} turns)\n" +
                    $"RP: {sign}{m.rank_points_delta} -> {m.new_rank_points} ({m.new_rank_tier})\n" +
                    $"Reward: +{m.dp_awarded} DP";
                await GameManager.Instance.RefreshWallet();
                RefreshAll();
            }
            catch (System.Exception e)
            {
                matchResultText.text = $"Match failed: {e.Message}";
            }
            finally
            {
                _busy = false;
                findMatchButton.interactable = true;
            }
        }
    }
}
