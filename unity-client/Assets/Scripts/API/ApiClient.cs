using System;
using System.Text;
using System.Threading.Tasks;
using UnityEngine;
using UnityEngine.Networking;

namespace DuelWorld.API
{
    public class ApiClient : MonoBehaviour
    {
        public static ApiClient Instance { get; private set; }

        [SerializeField] private string baseUrl = "https://duelworld-api-production.up.railway.app/api/v1";
        private string _token;

        private void Awake()
        {
            if (Instance != null) { Destroy(gameObject); return; }
            Instance = this;
            DontDestroyOnLoad(gameObject);
        }

        public void SetToken(string token) => _token = token;
        public bool IsAuthenticated => !string.IsNullOrEmpty(_token);

        public Task<T> Get<T>(string endpoint) => Send<T>(UnityWebRequest.Get(baseUrl + endpoint));

        public Task<T> Post<T>(string endpoint, object body) => SendJson<T>("POST", endpoint, body);
        public Task<T> Put<T>(string endpoint, object body)  => SendJson<T>("PUT", endpoint, body);
        public Task<T> Delete<T>(string endpoint)
        {
            var req = UnityWebRequest.Delete(baseUrl + endpoint);
            req.downloadHandler = new DownloadHandlerBuffer();
            return Send<T>(req);
        }

        private Task<T> SendJson<T>(string method, string endpoint, object body)
        {
            var req = new UnityWebRequest(baseUrl + endpoint, method);
            var json = body != null ? JsonUtility.ToJson(body) : "{}";
            req.uploadHandler   = new UploadHandlerRaw(Encoding.UTF8.GetBytes(json));
            req.downloadHandler = new DownloadHandlerBuffer();
            req.SetRequestHeader("Content-Type", "application/json");
            return Send<T>(req);
        }

        private Task<T> Send<T>(UnityWebRequest req)
        {
            req.SetRequestHeader("Accept", "application/json");
            req.SetRequestHeader("X-Device-Fingerprint", DeviceInfo.Fingerprint);
            if (!string.IsNullOrEmpty(_token))
                req.SetRequestHeader("Authorization", "Bearer " + _token);

            var tcs = new TaskCompletionSource<T>();
            req.SendWebRequest().completed += _ =>
            {
                if (req.result == UnityWebRequest.Result.Success)
                    tcs.SetResult(JsonUtility.FromJson<T>(req.downloadHandler.text));
                else
                    tcs.SetException(new Exception($"{req.responseCode}: {req.downloadHandler?.text}"));
                req.Dispose();
            };
            return tcs.Task;
        }
    }

    public static class DeviceInfo
    {
        public static string Fingerprint
        {
            get
            {
                var raw = Convert.ToBase64String(
                    Encoding.UTF8.GetBytes(
                        (SystemInfo.deviceUniqueIdentifier ?? "dev") +
                        (SystemInfo.processorType ?? "cpu") +
                        (SystemInfo.graphicsDeviceName ?? "gpu")
                    )
                );
                return raw.Length > 32 ? raw[..32] : raw;
            }
        }
    }
}
