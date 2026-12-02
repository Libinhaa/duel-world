using System.Collections;
using DuelWorld.API;
using UnityEngine;
using UnityEngine.Networking;
using UnityEngine.UI;

namespace DuelWorld.Cards
{
    public class CardDisplay : MonoBehaviour
    {
        [SerializeField] private Image cardArt;
        [SerializeField] private Text  nameText, typeText, atkText, defText, descText;

        public void SetCard(Card c)
        {
            nameText.text = c.name;
            typeText.text = c.type;
            descText.text = c.desc;
            if (c.atk >= 0) atkText.text = $"ATK / {c.atk}";
            if (c.def >= 0) defText.text = $"DEF / {c.def}";
            if (!string.IsNullOrEmpty(c.image_url_small))
                StartCoroutine(LoadArt(c.image_url_small));
        }

        private IEnumerator LoadArt(string url)
        {
            using var req = UnityWebRequestTexture.GetTexture(url);
            yield return req.SendWebRequest();
            if (req.result != UnityWebRequest.Result.Success) yield break;
            var t = DownloadHandlerTexture.GetContent(req);
            cardArt.sprite = Sprite.Create(t, new Rect(0,0,t.width,t.height), Vector2.one * 0.5f);
        }
    }
}
