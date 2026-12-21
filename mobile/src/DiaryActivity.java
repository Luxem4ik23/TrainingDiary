package ru.mirea.trainingdiary;

import android.app.Activity;
import android.os.Bundle;
import android.database.sqlite.SQLiteDatabase;
import android.database.Cursor;
import android.webkit.*;
import java.net.*;
import java.io.*;
import java.nio.charset.StandardCharsets;
import org.json.JSONObject;

public class DiaryActivity extends Activity {
    private WebView view;
    private SQLiteDatabase db;
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        db = openOrCreateDatabase("training.db", MODE_PRIVATE, null);
        db.execSQL("CREATE TABLE IF NOT EXISTS journal(id INTEGER PRIMARY KEY CHECK(id=1), body TEXT NOT NULL)");
        view = new WebView(this);
        view.getSettings().setJavaScriptEnabled(true);
        view.getSettings().setAllowContentAccess(false);
        view.getSettings().setAllowFileAccessFromFileURLs(false);
        view.getSettings().setAllowUniversalAccessFromFileURLs(false);
        view.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView w, WebResourceRequest r) { return true; }
        });
        view.setWebChromeClient(new WebChromeClient());
        view.addJavascriptInterface(new Bridge(), "Diary");
        setContentView(view);
        view.loadUrl("file:///android_asset/index.html");
    }
    private final class Bridge {
        @JavascriptInterface public String read() {
            try(Cursor c=db.rawQuery("SELECT body FROM journal WHERE id=1",null)){
                return c.moveToFirst()?c.getString(0):"{\"entries\":[]}";
            }
        }
        @JavascriptInterface public boolean save(String json) {
            try {new JSONObject(json).getJSONArray("entries");db.execSQL("INSERT OR REPLACE INTO journal VALUES(1,?)",new Object[]{json});return true;}
            catch(Exception e){return false;}
        }
        @JavascriptInterface public void request(String path,String method,String token,String body) {
            new Thread(()->{
                JSONObject response=new JSONObject();
                HttpURLConnection conn=null;
                try {
                    if(!path.matches("/(auth/(login|register)|diary)") || !method.matches("GET|PUT|POST"))throw new IOException();
                    conn=(HttpURLConnection)new URL("http://127.0.0.1:8080"+path).openConnection();
                    conn.setInstanceFollowRedirects(false);conn.setConnectTimeout(5000);conn.setReadTimeout(10000);conn.setRequestMethod(method);
                    conn.setRequestProperty("Content-Type","application/json");
                    if(!token.isEmpty())conn.setRequestProperty("Authorization","Bearer "+token);
                    if(!method.equals("GET")){conn.setDoOutput(true);try(OutputStream out=conn.getOutputStream()){out.write(body.getBytes(StandardCharsets.UTF_8));}}
                    int code=conn.getResponseCode();response.put("code",code);
                    if(code<300){try(BufferedReader in=new BufferedReader(new InputStreamReader(conn.getInputStream(),StandardCharsets.UTF_8))){
                        StringBuilder text=new StringBuilder();String line;while((line=in.readLine())!=null)text.append(line);response.put("text",text.toString());}}
                } catch(Exception e){try{response.put("code",0);}catch(Exception ignored){}}
                finally{if(conn!=null)conn.disconnect();}
                String result=JSONObject.quote(response.toString());
                runOnUiThread(()->view.evaluateJavascript("window.diaryResult("+result+")",null));
            }).start();
        }
    }
}
