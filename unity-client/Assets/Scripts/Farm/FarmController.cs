using System.Collections;
using DuelWorld.API;
using DuelWorld.Managers;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.Farm
{
    public class FarmController : MonoBehaviour
    {
        [Header("UI")]
        [SerializeField] private Text   rewardText;
        [SerializeField] private Text   hoursText;
        [SerializeField] private Button collectButton;
        [SerializeField] private GameObject loadingOverlay;

        private bool _busy;

        private void Start()
        {
            collectButton.onClick.AddListener(OnCollect);
            StartCoroutine(StatusLoop());
        }

        private async void OnCollect()
        {
            if (_busy) return;
            _busy = true;
            loadingOverlay.SetActive(true);
            try
            {
                var r = (await ApiClient.Instance.Post<FarmCollectResponse>("/farm/collect", new {})).reward;
                rewardText.text = $"+{r.duel_points:N0} DP  +{r.card_dust:N0} Dust";
                hoursText.text  = $"{r.hours_elapsed:F1}h collected";
                await GameManager.Instance.RefreshWallet();
            }
            catch (System.Exception e) { Debug.LogError("Collect: " + e.Message); }
            finally
            {
                _busy = false;
                loadingOverlay.SetActive(false);
            }
        }

        private IEnumerator StatusLoop()
        {
            while (true) { yield return new WaitForSeconds(60f); /* refresh timers */ }
        }
    }
}
