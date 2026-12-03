using System.Threading.Tasks;
using DuelWorld.API;
using UnityEngine;
using UnityEngine.SceneManagement;

namespace DuelWorld.Managers
{
    public class GameManager : MonoBehaviour
    {
        public static GameManager Instance { get; private set; }

        public string AccountID  { get; private set; }
        public long   DuelistID  { get; private set; }
        public string Username   { get; private set; }
        public Wallet Wallet     { get; private set; } = new();

        private void Awake()
        {
            if (Instance != null) { Destroy(gameObject); return; }
            Instance = this;
            DontDestroyOnLoad(gameObject);
        }

        private async void Start()
        {
            var token = PlayerPrefs.GetString("auth_token", "");
            if (!string.IsNullOrEmpty(token))
            {
                ApiClient.Instance.SetToken(token);
                try
                {
                    var hud = await ApiClient.Instance.Get<DuelistHUDSnapshot>("/me/hud");
                    AccountID = hud.account_id;
                    DuelistID = hud.duelist_id;
                    Username  = hud.username;
                    await RefreshWallet();
                    SceneManager.LoadScene("MainHub");
                    return;
                }
                catch (System.Exception e)
                {
                    Debug.LogWarning("Saved token expired or invalid: " + e.Message);
                    PlayerPrefs.DeleteKey("auth_token");
                    ApiClient.Instance.SetToken(null);
                }
            }
            SceneManager.LoadScene("Login");
        }

        public void OnLogin(AuthResponse r)
        {
            AccountID = r.account_id;
            DuelistID = r.duelist_id;
            Username  = r.username;
            ApiClient.Instance.SetToken(r.token);
            PlayerPrefs.SetString("auth_token", r.token);
            PlayerPrefs.Save();
        }

        public void Logout()
        {
            PlayerPrefs.DeleteKey("auth_token");
            ApiClient.Instance.SetToken(null);
            SceneManager.LoadScene("Login");
        }

        public async Task RefreshWallet()
        {
            try { Wallet = await ApiClient.Instance.Get<Wallet>("/me/wallet"); }
            catch (System.Exception e) { Debug.LogWarning("Wallet refresh: " + e.Message); }
        }
    }
}
