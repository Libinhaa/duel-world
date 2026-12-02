using DuelWorld.API;
using DuelWorld.Managers;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.UI
{
    public class TradeUI : MonoBehaviour
    {
        [Header("Initiate Trade")]
        [SerializeField] private InputField receiverIdInput;
        [SerializeField] private InputField offerCardIdInput;
        [SerializeField] private InputField requestCardIdInput;
        [SerializeField] private Button     sendTradeButton;
        [SerializeField] private Button     refreshButton;
        [SerializeField] private Text       statusText;

        private void Start()
        {
            sendTradeButton.onClick.AddListener(OnSendTrade);
            refreshButton.onClick.AddListener(RefreshTrades);
            RefreshTrades();
        }

        public async void RefreshTrades()
        {
            try
            {
                var res = await ApiClient.Instance.Get<TradeListResponse>("/trades");
                statusText.text = $"Active/recent trades: {res.trades?.Length ?? 0}";
            }
            catch (System.Exception e)
            {
                statusText.text = $"Trade load error: {e.Message}";
            }
        }

        private async void OnSendTrade()
        {
            if (!long.TryParse(offerCardIdInput.text, out var offerId) ||
                !long.TryParse(requestCardIdInput.text, out var reqId) ||
                string.IsNullOrWhiteSpace(receiverIdInput.text))
            {
                statusText.text = "Fill receiver ID, offered card ID, and requested card ID";
                return;
            }
            try
            {
                var res = await ApiClient.Instance.Post<TradeResponse>("/trades", new InitiateTradeReq
                {
                    receiver_id = receiverIdInput.text.Trim(),
                    offered_cards = new[] { new TradeCardInput { card_id = offerId, quantity = 1 } },
                    requested_cards = new[] { new TradeCardInput { card_id = reqId, quantity = 1 } }
                });
                statusText.text = $"Trade {res.trade.id} sent (tax: {res.trade.tax_dp} DP)";
                RefreshTrades();
            }
            catch (System.Exception e)
            {
                statusText.text = $"Trade error: {e.Message}";
            }
        }

        public async void ConfirmTrade(string tradeId)
        {
            try
            {
                var res = await ApiClient.Instance.Put<TradeResponse>($"/trades/{tradeId}/confirm", new { });
                await GameManager.Instance.RefreshWallet();
                statusText.text = $"Trade status: {res.trade.status}";
                RefreshTrades();
            }
            catch (System.Exception e)
            {
                statusText.text = $"Confirm error: {e.Message}";
            }
        }
    }
}
