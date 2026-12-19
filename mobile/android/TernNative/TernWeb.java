package land.tern.host;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.Rect;
import android.net.Uri;
import android.os.Message;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewTreeObserver;
import android.webkit.JavascriptInterface;
import android.webkit.PermissionRequest;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;

import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

import ternnative.Ternnative;

/**
 * An <iframe>: an android.webkit.WebView Go lays out like any box
 * (mobile/frames.go, docs/native/web-views.md). It loads the frame's src,
 * or its srcdoc with the app's base URL; navigation stays in it,
 * target=_blank and window.open go to the system browser. The page's
 * window.parent.postMessage reaches the app as a message event, and the
 * app's contentWindow.postMessage reaches the page, through a small script
 * the frame adds to each page.
 */
@SuppressLint("ViewConstructor")
final class TernWeb extends FrameLayout implements TernView {
    String key = "";
    int node;
    String title = "";
    final Frames.Box box = new Frames.Box();
    /** The element gets load when a page has loaded. */
    Runnable loaded;
    /** A message the page posted to its parent: the JSON detail of the
     * element's tern:message event, {data, origin, target}. */
    java.util.function.Consumer<String> message;

    // The flags Go sends (View.Web, mobile/frames.go).
    static final int NO_SCRIPTS = 1, NO_POPUPS = 2, OPAQUE = 4, LAZY = 8, AUTOPLAY = 16, CAMERA = 32, MICROPHONE = 64, FULLSCREEN = 128;

    private final Activity activity;
    private WebView web;
    private int flags = -1;
    private String src = "", doc, referrer = "";
    private boolean finished, pending;
    private final List<String[]> queued = new ArrayList<>();
    /** The token the page's script posts with: a frame inside the page
     * can't read it, so it can't post as the page. */
    private final String token;
    private View fullscreen;
    private WebChromeClient.CustomViewCallback fullscreenDone;
    private final ViewTreeObserver.OnScrollChangedListener scrolled = this::reveal;

    TernWeb(Activity a) {
        super(a);
        activity = a;
        byte[] b = new byte[16];
        new SecureRandom().nextBytes(b);
        StringBuilder t = new StringBuilder();
        for (byte x : b) t.append(String.format("%02x", x));
        token = t.toString();
        setBackground(box);
        setClipToOutline(true);
        // Chrome's DevTools (chrome://inspect), in every build but a store build.
        WebView.setWebContentsDebuggingEnabled(Ternnative.scripts());
    }

    @Override public String key() { return key; }
    @Override public int node() { return node; }
    @Override public String kind() { return "web"; }
    @Override public String label() { return title; }
    @Override public boolean checked() { return false; }

    /** set shows the view's spec: a new WebView when the flags changed, a
     * new load when the page did. */
    void set(String src, String doc, int flags, String referrer, int inset) {
        if (src == null) src = "";
        if (referrer == null) referrer = "";
        if (flags != this.flags || web == null) {
            this.flags = flags;
            make();
            this.src = "";
            this.doc = null;
        }
        ViewGroup.LayoutParams lp = web.getLayoutParams();
        if (lp instanceof FrameLayout.LayoutParams && ((FrameLayout.LayoutParams) lp).leftMargin != inset) {
            FrameLayout.LayoutParams f = (FrameLayout.LayoutParams) lp;
            f.setMargins(inset, inset, inset, inset);
            web.setLayoutParams(f);
        }
        if (src.equals(this.src) && java.util.Objects.equals(doc, this.doc)) return;
        this.src = src;
        this.doc = doc;
        this.referrer = referrer;
        if ((flags & LAZY) != 0 && !onScreen()) {
            pending = true;
            return;
        }
        load();
    }

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    private void make() {
        if (web != null) {
            removeView(web);
            web.destroy();
        }
        WebView w = new WebView(activity);
        w.setBackgroundColor(0);
        WebSettings ws = w.getSettings();
        ws.setJavaScriptEnabled((flags & NO_SCRIPTS) == 0);
        ws.setDomStorageEnabled(true);
        ws.setAllowFileAccess(false);
        ws.setAllowContentAccess(false);
        // allow="autoplay": media plays without a tap, as a call needs.
        ws.setMediaPlaybackRequiresUserGesture((flags & AUTOPLAY) == 0);
        ws.setSupportMultipleWindows(true);
        ws.setJavaScriptCanOpenWindowsAutomatically((flags & NO_POPUPS) == 0);
        w.addJavascriptInterface(new Bridge(), "__ternFrameHost");
        w.setWebViewClient(new Client());
        w.setWebChromeClient(new Chrome());
        addView(w, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        web = w;
        finished = false;
    }

    private void load() {
        pending = false;
        finished = false;
        if (web == null) return;
        if (doc != null) {
            // The script first: a srcdoc page can post as it starts.
            String html = "<script>" + script() + "</script>" + doc;
            web.loadDataWithBaseURL(src.isEmpty() ? null : src, html, "text/html", "utf-8", null);
            return;
        }
        if (src.isEmpty()) {
            web.loadUrl("about:blank");
            return;
        }
        Map<String, String> headers = new HashMap<>();
        if (!referrer.isEmpty()) headers.put("Referer", referrer);
        web.loadUrl(src, headers);
    }

    private boolean onScreen() {
        if (!isAttachedToWindow()) return false;
        Rect r = new Rect();
        return getGlobalVisibleRect(r);
    }

    private void reveal() {
        if (pending && onScreen()) load();
    }

    @Override protected void onAttachedToWindow() {
        super.onAttachedToWindow();
        getViewTreeObserver().addOnScrollChangedListener(scrolled);
        post(this::reveal);
    }

    @Override protected void onDetachedFromWindow() {
        getViewTreeObserver().removeOnScrollChangedListener(scrolled);
        super.onDetachedFromWindow();
    }

    @Override protected void onLayout(boolean changed, int l, int t, int r, int b) {
        super.onLayout(changed, l, t, r, b);
        if (pending) post(this::reveal);
    }

    /** destroy frees the WebView: the element is gone. */
    void destroy() {
        if (web != null) {
            removeView(web);
            web.destroy();
            web = null;
        }
        pending = false;
        queued.clear();
        waiting.remove(this);
    }

    /** post delivers the app's message (JSON: {data, origin}) to the page
     * if its origin is target ("*": any). Before the page loaded, it waits. */
    void post(String json, String target) {
        if (json == null) json = "null";
        if (target == null) target = "*";
        if (!finished || web == null) {
            queued.add(new String[] {json, target});
            return;
        }
        web.evaluateJavascript("window.__ternFrame && window.__ternFrame.deliver(" + json + ", "
                + org.json.JSONObject.quote(target) + ")", null);
    }

    /** Messages from the page's script, on WebView's own thread. */
    private final class Bridge {
        @JavascriptInterface
        public void postMessage(String token, String json, String target, String origin) {
            if (!TernWeb.this.token.equals(token)) return;
            post(() -> {
                if (message == null || node == 0) return;
                try {
                    org.json.JSONObject wrapped = new org.json.JSONObject(json);
                    Object data = wrapped.opt("d");
                    String detail = new org.json.JSONObject()
                            .put("data", data == null ? org.json.JSONObject.NULL : data)
                            .put("origin", origin == null || origin.isEmpty() ? "null" : origin)
                            .put("target", target == null ? "*" : target)
                            .toString();
                    message.accept(detail);
                } catch (org.json.JSONException ignored) {
                    // Not what the script sends.
                }
            });
        }
    }

    private final class Client extends WebViewClient {
        @Override public void onPageStarted(WebView v, String url, Bitmap icon) {
            finished = false;
            v.evaluateJavascript(script(), null);
        }

        @Override public void onPageFinished(WebView v, String url) {
            v.evaluateJavascript(script(), null);
            finished = true;
            List<String[]> q = new ArrayList<>(queued);
            queued.clear();
            for (String[] m : q) TernWeb.this.post(m[0], m[1]);
            if (loaded != null && node != 0) loaded.run();
        }

        @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
            String scheme = r.getUrl().getScheme() == null ? "" : r.getUrl().getScheme().toLowerCase(java.util.Locale.ROOT);
            switch (scheme) {
                case "http": case "https": case "about": case "data": case "blob":
                    return false; // the frame's own navigation
                default:
                    // mailto:, tel:, an app's scheme: the system opens it.
                    if (r.isForMainFrame() && r.hasGesture()) open(r.getUrl());
                    return true;
            }
        }

        @Override public boolean onRenderProcessGone(WebView v, android.webkit.RenderProcessGoneDetail d) {
            // The page's process ended (memory): a new WebView loads it again.
            if (v == web) {
                removeView(v);
                v.destroy();
                web = null;
                int f = flags;
                flags = -1;
                String s = src, dc = doc;
                src = "";
                TernWeb.this.doc = null;
                set(s, dc, f, referrer, 0);
            }
            return true;
        }
    }

    private final class Chrome extends WebChromeClient {
        @Override public boolean onCreateWindow(WebView v, boolean dialog, boolean gesture, Message result) {
            // target=_blank, window.open: the system browser gets the URL
            // the new window would load.
            if ((flags & NO_POPUPS) != 0) return false;
            WebView probe = new WebView(activity);
            probe.setWebViewClient(new WebViewClient() {
                @Override public boolean shouldOverrideUrlLoading(WebView pv, WebResourceRequest r) {
                    open(r.getUrl());
                    pv.destroy();
                    return true;
                }
            });
            WebView.WebViewTransport t = (WebView.WebViewTransport) result.obj;
            t.setWebView(probe);
            result.sendToTarget();
            return true;
        }

        @Override public void onPermissionRequest(PermissionRequest r) {
            post(() -> permission(r));
        }

        @Override public void onShowCustomView(View v, CustomViewCallback done) {
            if ((flags & FULLSCREEN) == 0) {
                done.onCustomViewHidden();
                return;
            }
            ViewGroup decor = (ViewGroup) activity.getWindow().getDecorView();
            fullscreen = v;
            fullscreenDone = done;
            v.setBackgroundColor(0xff000000);
            decor.addView(v, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        }

        @Override public void onHideCustomView() {
            if (fullscreen != null) ((ViewGroup) activity.getWindow().getDecorView()).removeView(fullscreen);
            if (fullscreenDone != null) fullscreenDone.onCustomViewHidden();
            fullscreen = null;
            fullscreenDone = null;
        }
    }

    private void open(Uri u) {
        try {
            activity.startActivity(new Intent(Intent.ACTION_VIEW, u).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
        } catch (ActivityNotFoundException ignored) {
            // Nothing opens it.
        }
    }

    // Camera and microphone: what allow grants the frame and the app
    // declares (tern.json: mobile.permissions); Android asks the user as
    // for the app.

    static final int REQ_MEDIA = 0x7e0b;
    private static final Map<TernWeb, PermissionRequest> waiting = Collections.synchronizedMap(new HashMap<>());

    private void permission(PermissionRequest r) {
        List<String> grant = new ArrayList<>();
        List<String> ask = new ArrayList<>();
        for (String res : r.getResources()) {
            String perm = null;
            int bit = 0;
            if (PermissionRequest.RESOURCE_VIDEO_CAPTURE.equals(res)) {
                perm = Manifest.permission.CAMERA;
                bit = CAMERA;
            } else if (PermissionRequest.RESOURCE_AUDIO_CAPTURE.equals(res)) {
                perm = Manifest.permission.RECORD_AUDIO;
                bit = MICROPHONE;
            }
            if (perm == null || (flags & bit) == 0 || !declared(perm)) continue;
            grant.add(res);
            if (activity.checkSelfPermission(perm) != PackageManager.PERMISSION_GRANTED) ask.add(perm);
        }
        if (grant.isEmpty()) {
            r.deny();
            return;
        }
        if (ask.isEmpty()) {
            r.grant(grant.toArray(new String[0]));
            return;
        }
        waiting.put(this, r);
        activity.requestPermissions(ask.toArray(new String[0]), REQ_MEDIA);
    }

    /** The answer to the permission request: the waiting pages get what
     * the user granted (TernActivity). */
    static void permissionsResult(Activity a, int request) {
        if (request != REQ_MEDIA) return;
        Map<TernWeb, PermissionRequest> all;
        synchronized (waiting) {
            all = new HashMap<>(waiting);
            waiting.clear();
        }
        for (Map.Entry<TernWeb, PermissionRequest> e : all.entrySet()) {
            PermissionRequest r = e.getValue();
            List<String> ok = new ArrayList<>();
            for (String res : r.getResources()) {
                String perm = PermissionRequest.RESOURCE_VIDEO_CAPTURE.equals(res) ? Manifest.permission.CAMERA
                        : PermissionRequest.RESOURCE_AUDIO_CAPTURE.equals(res) ? Manifest.permission.RECORD_AUDIO : null;
                int bit = Manifest.permission.CAMERA.equals(perm) ? CAMERA : MICROPHONE;
                if (perm != null && (e.getKey().flags & bit) != 0 && a.checkSelfPermission(perm) == PackageManager.PERMISSION_GRANTED) ok.add(res);
            }
            if (ok.isEmpty()) r.deny();
            else r.grant(ok.toArray(new String[0]));
        }
    }

    private boolean declared(String p) {
        try {
            String[] ps = activity.getPackageManager()
                    .getPackageInfo(activity.getPackageName(), PackageManager.GET_PERMISSIONS).requestedPermissions;
            if (ps != null) for (String x : ps) if (x.equals(p)) return true;
        } catch (PackageManager.NameNotFoundException ignored) {
        }
        return false;
    }

    /** The script every page in the frame runs: window.parent (and top)
     * post to the app, and __ternFrame.deliver fires the app's messages as
     * message events, if the page's origin is their target. */
    private String script() {
        return "(function(){if(window.__ternFrame)return;var h=window.__ternFrameHost;if(!h)return;var tk=" + org.json.JSONObject.quote(token) + ";"
                + "var P={postMessage:function(data,target){if(target&&typeof target==='object')target=target.targetOrigin;"
                + "if(target===undefined)target='/';target=String(target);"
                + "if(target!=='*'&&target!=='/'){try{target=new URL(target).origin}catch(e){throw new DOMException(\"Invalid target origin '\"+target+\"'\",'SyntaxError')}}"
                + "if(target==='/')target=location.origin;var json;"
                + "try{json=JSON.stringify({d:data},function(k,v){if(typeof v==='function'||typeof v==='symbol'||typeof v==='bigint')throw new DOMException(typeof v+' could not be cloned','DataCloneError');return v})}"
                + "catch(e){if(e&&e.name==='DataCloneError')throw e;throw new DOMException(String(e&&e.message||e),'DataCloneError')}"
                + "h.postMessage(tk,json,target,location.origin)},get closed(){return false}};"
                + "try{Object.defineProperty(window,'parent',{get:function(){return P},configurable:true})}catch(e){}"
                + "try{Object.defineProperty(window,'top',{get:function(){return P},configurable:true})}catch(e){}"
                + "Object.defineProperty(window,'__ternFrame',{value:{deliver:function(m,target){if(target!=='*'&&target!==location.origin)return;"
                + "var e=new MessageEvent('message',{data:m.data,origin:m.origin});Object.defineProperty(e,'source',{value:P});window.dispatchEvent(e)}}})})();";
    }
}
