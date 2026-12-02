using DuelWorld.API;
using DuelWorld.Managers;
using UnityEngine;
using UnityEngine.UI;

namespace DuelWorld.UI
{
    public class MarketUI : MonoBehaviour
    {
        [Header("Search & List")]
        [SerializeField] private InputField archetypeFilterInput;
        [SerializeField] private Button     refreshButton;
        [SerializeField] private Text       statusText;

        [Header("Create Listing")]
        [SerializeField] private InputField cardIdInput;
        [SerializeField] private InputField priceInput;
        [SerializeField] private Button     createListingButton;

        private void Start()
        {
            refreshButton.onClick.AddListener(RefreshMarket);
            createListingButton.onClick.AddListener(OnCreateListing);
            RefreshMarket();
        }

        public async void RefreshMarket()
        {
            try
            {
                var arch = UnityEngine.Networking.UnityWebRequest.EscapeURL(archetypeFilterInput.text ?? "");
                var res = await ApiClient.Instance.Get<MarketListResponse>($"/market?limit=24&archetype={arch}");
                statusText.text = $"Loaded {res.listings?.Length ?? 0} active listings";
            }
            catch (System.Exception e)
            {
                statusText.text = $"Market error: {e.Message}";
            }
        }

        public async void BuyListing(string listingId)
        {
            try
            {
                await ApiClient.Instance.Post<StatusResponse>($"/market/{listingId}/buy", new { });
                await GameManager.Instance.RefreshWallet();
                statusText.text = "Purchase successful!";
                RefreshMarket();
            }
            catch (System.Exception e)
            {
                statusText.text = $"Buy failed: {e.Message}";
            }
        }

        private async void OnCreateListing()
        {
            if (!long.TryParse(cardIdInput.text, out var cardId) || !long.TryParse(priceInput.text, out var price))
            {
                statusText.text = "Enter valid Card ID and Price (DP)";
                return;
            }
            try
            {
                await ApiClient.Instance.Post<StatusResponse>("/market", new CreateListingReq
                {
                    card_id = cardId,
                    quantity = 1,
                    mode = "buyout",
                    price_dp = price
                });
                await GameManager.Instance.RefreshWallet();
                statusText.text = "Listing created!";
                RefreshMarket();
            }
            catch (System.Exception e)
            {
                statusText.text = $"List failed: {e.Message}";
            }
        }
    }
}
