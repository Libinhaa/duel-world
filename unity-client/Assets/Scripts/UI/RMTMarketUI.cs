using DuelWorld.API;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.UI
{
    public class RMTMarketUI : MonoBehaviour
    {
        [Header("Wallet & Status")]
        [SerializeField] private Text   rmtWalletText;
        [SerializeField] private Text   statusText;
        [SerializeField] private Button refreshButton;
        [SerializeField] private Button payoutButton;

        [Header("List Card for USD")]
        [SerializeField] private InputField cardIdInput;
        [SerializeField] private InputField priceCentsInput;
        [SerializeField] private Button     listButton;

        private void Start()
        {
            refreshButton.onClick.AddListener(RefreshRMT);
            payoutButton.onClick.AddListener(OnRequestPayout);
            listButton.onClick.AddListener(OnCreateRMTListing);
            RefreshRMT();
        }

        public async void RefreshRMT()
        {
            try
            {
                var w = await ApiClient.Instance.Get<RMTWallet>("/rmt/wallet");
                rmtWalletText.text = $"USD Balance: ${w.available_usd_cents / 100f:F2} | Monthly Sales: ${w.monthly_sales_usd_cents / 100f:F2} | KYC: {(w.kyc_verified ? "Verified" : "Unverified")}";

                var list = await ApiClient.Instance.Get<RMTListResponse>("/rmt/listings?limit=24");
                statusText.text = $"Loaded {list.listings?.Length ?? 0} official RMT listings";
            }
            catch (System.Exception e) { statusText.text = $"RMT error: {e.Message}"; }
        }

        public async void BuyRMTListing(string listingId)
        {
            try
            {
                var res = await ApiClient.Instance.Post<RMTOrderResponse>($"/rmt/listings/{listingId}/buy", new { });
                statusText.text = $"Purchased! Gross ${res.order.gross_usd_cents / 100f:F2} (15% platform fee)";
                RefreshRMT();
            }
            catch (System.Exception e) { statusText.text = $"Purchase failed: {e.Message}"; }
        }

        private async void OnCreateRMTListing()
        {
            if (!long.TryParse(cardIdInput.text, out var cardId) || !long.TryParse(priceCentsInput.text, out var cents))
            {
                statusText.text = "Enter valid Card ID and Price in USD cents (e.g. 500 = $5.00)";
                return;
            }
            try
            {
                await ApiClient.Instance.Post<StatusResponse>("/rmt/listings", new CreateRMTListingReq
                {
                    card_id = cardId,
                    quantity = 1,
                    price_usd_cents = cents
                });
                statusText.text = "RMT listing created!";
                RefreshRMT();
            }
            catch (System.Exception e) { statusText.text = $"RMT list failed: {e.Message}"; }
        }

        private async void OnRequestPayout()
        {
            try
            {
                var res = await ApiClient.Instance.Post<PayoutResponse>("/rmt/payout", new PayoutReq { amount_usd_cents = 1000 });
                statusText.text = $"Payout {res.payout_id} ({res.status})";
                RefreshRMT();
            }
            catch (System.Exception e) { statusText.text = $"Payout failed: {e.Message}"; }
        }
    }
}
