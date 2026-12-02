using System.Collections;
using DuelWorld.API;
using DuelWorld.Managers;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.Battle
{
    public class BattleController : MonoBehaviour
    {
        [Header("UI")]
        [SerializeField] private Text   opponentNameText;
        [SerializeField] private Text   playerLPText;
        [SerializeField] private Text   opponentLPText;
        [SerializeField] private Text   duelLogText;
        [SerializeField] private Text   resultText;
        [SerializeField] private Button startDuelButton;

        [Header("Config")]
        [SerializeField] private int   zoneId = 1;
        [SerializeField] private int   subZoneId = 1;
        [SerializeField] private float eventStepDelay = 0.6f;

        private bool _busy;

        private void Start()
        {
            startDuelButton.onClick.AddListener(OnStartDuel);
        }

        private async void OnStartDuel()
        {
            if (_busy) return;
            _busy = true;
            startDuelButton.interactable = false;
            duelLogText.text = "Starting auto-duel...";
            resultText.text = "";

            try
            {
                var res = await ApiClient.Instance.Post<DuelResponse>("/duels/pve", new StartDuelReq
                {
                    zone_id = zoneId,
                    subzone_id = subZoneId
                });
                StartCoroutine(PlayReplay(res.duel));
            }
            catch (System.Exception e)
            {
                duelLogText.text = $"Duel failed: {e.Message}";
                _busy = false;
                startDuelButton.interactable = true;
            }
        }

        private IEnumerator PlayReplay(DuelResult duel)
        {
            opponentNameText.text = duel.opponent_name;
            playerLPText.text = "8000 LP";
            opponentLPText.text = "8000 LP";
            duelLogText.text = "";

            if (duel.events != null)
            {
                foreach (var ev in duel.events)
                {
                    duelLogText.text += $"[T{ev.turn}] {ev.details}\n";
                    yield return new WaitForSeconds(eventStepDelay);
                }
            }

            playerLPText.text = $"{duel.player_lp_left} LP";
            opponentLPText.text = $"{duel.opponent_lp_left} LP";
            resultText.text = duel.player_won
                ? $"VICTORY! +{duel.dp_awarded} DP | +{duel.xp_awarded} XP (Lv.{duel.new_duelist_level})"
                : $"DEFEAT  +{duel.dp_awarded} DP | +{duel.xp_awarded} XP";

            _ = GameManager.Instance.RefreshWallet();
            _busy = false;
            startDuelButton.interactable = true;
        }
    }
}
