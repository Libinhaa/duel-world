using System;
using DuelWorld.API;
using DuelWorld.Managers;
using TMPro;
using UnityEngine;
using UnityEngine.SceneManagement;
using UnityEngine.UI;

namespace DuelWorld.UI
{
    public class LoginUI : MonoBehaviour
    {
        [SerializeField] private TMP_InputField usernameInput;
        [SerializeField] private TMP_InputField emailInput;
        [SerializeField] private TMP_InputField passwordInput;
        [SerializeField] private Button loginButton;
        [SerializeField] private Button registerButton;
        [SerializeField] private TextMeshProUGUI statusText;

        private void Awake()
        {
            if (loginButton) loginButton.onClick.AddListener(OnLoginClicked);
            if (registerButton) registerButton.onClick.AddListener(OnRegisterClicked);
        }

        private async void OnLoginClicked()
        {
            try
            {
                var res = await ApiClient.Instance.Post<AuthResponse>("/auth/login", new LoginPayload
                {
                    email = emailInput.text.Trim(),
                    password = passwordInput.text
                });
                GameManager.Instance.OnLogin(res);
                SceneManager.LoadScene("MainHub");
            }
            catch (Exception e) { if (statusText) statusText.text = "Login failed: " + e.Message; }
        }

        private async void OnRegisterClicked()
        {
            try
            {
                var res = await ApiClient.Instance.Post<AuthResponse>("/auth/register", new RegisterPayload
                {
                    username = usernameInput.text.Trim(),
                    email = emailInput.text.Trim(),
                    password = passwordInput.text
                });
                GameManager.Instance.OnLogin(res);
                SceneManager.LoadScene("MainHub");
            }
            catch (Exception e) { if (statusText) statusText.text = "Register failed: " + e.Message; }
        }

        [Serializable] private class LoginPayload { public string email; public string password; }
        [Serializable] private class RegisterPayload { public string username; public string email; public string password; }
    }
}
