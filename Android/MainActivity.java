package com.lywildcard.filetransfer;
import android.Manifest;
import android.app.*;
import android.content.*;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.graphics.*;
import android.graphics.drawable.*;
import android.net.Uri;
import android.os.*;
import android.provider.*;
import android.text.*;
import android.text.format.DateFormat;
import android.view.*;
import android.view.inputmethod.*;
import android.widget.*;
import android.util.Base64;
import org.json.*;
import java.io.*;
import java.net.*;
import java.util.*;
import java.util.function.*;

public final class MainActivity extends Activity {
    static final int WHITE=0xffffffff,MUTED=0xffa4b7d0,AQUA=0xff55eade,VIOLET=0xffc5a8ff,
        NIGHT=0xff071225,SURFACE=0xff14283f,BORDER=0xff2d435d,RED=0xffff989b;
    static final int CAMERA=90,FILES=91,TREE=92,SAVE=93,PHOTOS=94;
    Core core;
    final Handler main=new Handler(Looper.getMainLooper());
    final Map<String,Bitmap> cache=new HashMap<>();
    final List<String> ips=new ArrayList<>();
    JSONObject state=new JSONObject(),config=new JSONObject();
    String screen="home",previous="home",draft="",detail="",query="",pickerTarget="",folder="",address="",lastError="";
    boolean wide,inbox,unread,foreground,started,fetching,work,enterScan,opening;
    int notice;
    FrameLayout root;
    LinearLayout outer,bar,body;
    ScrollView scroll;
    TextView toast;
    EditText port,password;
    CheckBox clearPass;
    Dialog modal;
    ScannerView scanner;
    File support;
    final Runnable loop=new Runnable(){public void run(){
        if(!foreground)return;
        if(started&&!fetching)refresh();
        main.postDelayed(this,state.optInt("slots")>0?210:650);
    }};
    int dp(float v){return Math.round(getResources().getDisplayMetrics().density*v);}
    int size(int n){return n<0?n:dp(n);}
    boolean tablet(){return getResources().getConfiguration().smallestScreenWidthDp>=600;}
    String downloads(){return Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS).getAbsolutePath();}
    boolean allowed(){return Environment.isExternalStorageManager();}
    String ip(){String s=config.optString("Address");return ips.contains(s)?s:ips.isEmpty()?"127.0.0.1":ips.get(0);}
    String endpoint(){return ip()+":"+config.optInt("Port",9000);}
    void addresses(){
        ips.clear();
        try{
            for(NetworkInterface n:Collections.list(NetworkInterface.getNetworkInterfaces())){
                if(!n.isUp()||n.isLoopback())continue;
                for(InetAddress a:Collections.list(n.getInetAddresses()))if(a instanceof Inet4Address&&a.isSiteLocalAddress()&&!ips.contains(a.getHostAddress()))ips.add(a.getHostAddress());
            }
        }catch(Exception ignored){}
    }
    // Focus belongs to the page until the user explicitly taps a field.
    private void focusPage(ViewGroup page){
        page.setDescendantFocusability(ViewGroup.FOCUS_BEFORE_DESCENDANTS);
        page.setFocusableInTouchMode(true);
        page.requestFocus();
    }
    private void endEditing(ViewGroup page){
        View field=page.findFocus();
        if(!(field instanceof EditText))return;
        getSystemService(InputMethodManager.class).hideSoftInputFromWindow(field.getWindowToken(),0);
        field.clearFocus();
        page.requestFocus();
    }
    private void dismissOutside(ViewGroup page,MotionEvent event){
        if(event.getActionMasked()!=MotionEvent.ACTION_DOWN)return;
        View field=page.findFocus();
        if(!(field instanceof EditText))return;
        int[] xy=new int[2];
        field.getLocationInWindow(xy);
        float x=event.getX()-xy[0],y=event.getY()-xy[1];
        if(x<0||y<0||x>=field.getWidth()||y>=field.getHeight())endEditing(page);
    }
    @Override public boolean dispatchTouchEvent(MotionEvent event){
        dismissOutside(root,event);
        return super.dispatchTouchEvent(event);
    }
    private ScrollView scrollArea(){
        ScrollView area=new ScrollView(this);
        area.setVerticalScrollBarEnabled(false);
        return area;
    }
    public void onCreate(Bundle b){
        super.onCreate(b);
        getWindow().setStatusBarColor(NIGHT);getWindow().setNavigationBarColor(NIGHT);
        root=new FrameLayout(this);root.setBackgroundColor(NIGHT);focusPage(root);setContentView(root);
        root.setOnApplyWindowInsetsListener((v,i)->{
            Insets in=i.getInsets(WindowInsets.Type.systemBars()|WindowInsets.Type.displayCutout()|WindowInsets.Type.ime());
            v.setPadding(in.left,in.top,in.right,in.bottom);return i;
        });
        support=new File(getFilesDir(),"FileTransfer");
        addresses();
        try{
            core=new Core(getApplicationContext());
            core.ask("start",(s,e)->{
                if(!e.isEmpty()){lastError=e;render();return;}
                started=true;state=s;config=s.optJSONObject("config");
                if(foreground)activate();
            },"dir",support.getAbsolutePath(),"folder",downloads(),"model",tablet()?"Android Tablet":"Android Phone","paths",new JSONArray(ips));
        }catch(Exception e){lastError="无法启动传输服务，请重新安装适合本机架构的版本";}
        render();
    }
    public void onResume(){
        super.onResume();foreground=true;addresses();
        if(started)activate();
        main.removeCallbacks(loop);main.post(loop);
        if(enterScan&&cameraGranted()){enterScan=false;startCamera();}
    }
    public void onPause(){
        endEditing(root);
        if(modal!=null)endEditing((ViewGroup)modal.findViewById(android.R.id.content));
        foreground=false;main.removeCallbacks(loop);
        if(core!=null&&started)core.ask("flush",null);
        if(scanner!=null)closeDialog();
        super.onPause();
    }
    public void onStop(){if(modal!=null&&modal.getWindow().getAttributes().flags!=0&&(modal.getWindow().getAttributes().flags&WindowManager.LayoutParams.FLAG_SECURE)!=0)closeDialog();super.onStop();}
    public void onDestroy(){main.removeCallbacksAndMessages(null);closeDialog();if(core!=null)core.close();super.onDestroy();}
    public void onConfigurationChanged(Configuration c){super.onConfigurationChanged(c);render();}
    void activate(){
        if(!allowed()){
            if(state.optBoolean("ready"))core.ask("suspend",null,"text","存储权限已关闭");
            lastError="请授权访问文件，以读写下载目录并保留隐藏文件。";render();
            if(!getPreferences(0).getBoolean("storageShown",false)){
                getPreferences(0).edit().putBoolean("storageShown",true).apply();
                storageSettings();
            }
            return;
        }
        if(opening)return;
        opening=true;new File(downloads()).mkdirs();
        core.ask("apply",(v,e)->{opening=false;lastError=e;refresh();if(!e.isEmpty())render();},"paths",new JSONArray(ips));
    }
    void storageSettings(){
        try{startActivity(new Intent(Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION,Uri.parse("package:"+getPackageName())));}
        catch(Exception e){startActivity(new Intent(Settings.ACTION_MANAGE_ALL_FILES_ACCESS_PERMISSION));}
    }
    // Compare the immutable snapshots off the UI thread. Counters change much
    // more often than the set of cards, controls or file names.
    static final class Changes {
        final Map<String,JSONObject> progress=new HashMap<>();
        final List<Integer> changedFiles=new ArrayList<>();
        boolean controls,structure,slots,prune;
        long up,down;
        static final String[] controlsKeys={"config","ready","password","problem","devices","selected","text","from"};
        static final String[] rowKeys={"ID","State","Name","Title","Sent","Peer","Reason","Folder","Album","Total","Finished"};
        static boolean differs(JSONObject a,JSONObject b,String[] keys){
            for(String key:keys)if(!a.optString(key).equals(b.optString(key)))return true;
            return false;
        }
        Changes(JSONObject before,JSONObject after,String detail){
            controls=differs(before,after,controlsKeys);
            slots=before.optInt("slots")!=after.optInt("slots");
            JSONArray old=before.optJSONArray("tasks"),now=after.optJSONArray("tasks");
            int count=now==null?0:now.length();
            structure=(old==null?0:old.length())!=count;
            for(int i=0;i<count;i++){
                JSONObject job=now.optJSONObject(i),prev=old==null?null:old.optJSONObject(i);
                String key=job.optString("ID"),status=job.optString("State");
                if("传输中".equals(status)){
                    if(!job.optBoolean("Sent"))down+=job.optLong("Rate");
                    else if(job.optString("Peer").equals(after.optString("selected")))up+=job.optLong("Rate");
                }
                if(prev==null||differs(prev,job,rowKeys)){
                    structure=true;
                    if("传输完成".equals(status)&&job.optBoolean("Sent"))prune=true;
                    continue;
                }
                boolean dirty=prev.optLong("Bytes")!=job.optLong("Bytes")||prev.optLong("Rate")!=job.optLong("Rate");
                if(key.equals(detail)){
                    JSONArray a=prev.optJSONArray("Items"),b=job.optJSONArray("Items");
                    if(a.length()!=b.length()){structure=true;continue;}
                    for(int k=0;k<b.length();k++){
                        JSONObject x=a.optJSONObject(k),y=b.optJSONObject(k);
                        if(!x.optString("Path").equals(y.optString("Path"))||!x.optString("Local").equals(y.optString("Local"))
                            ||x.optBoolean("Done")&&!y.optBoolean("Done")){
                            structure=true;break;
                        }
                        if(x.optLong("Offset")!=y.optLong("Offset")||x.optBoolean("Done")!=y.optBoolean("Done")){
                            changedFiles.add(k);dirty=true;
                        }
                    }
                }
                if(dirty)progress.put(key,job);
            }
        }
    }
    final Map<String,Consumer<JSONObject>> bindings=new HashMap<>();
    final Map<Integer,Consumer<JSONObject>> fileBindings=new HashMap<>();
    TextView slotCount;
    final TextView[] rateNumber=new TextView[2],rateUnit=new TextView[2];
    void setLabel(TextView t,String value){
        if(t!=null&&!TextUtils.equals(t.getText(),value))t.setText(value);
    }
    void updateRate(int index,long value){
        if(rateNumber[index]==null)return;
        String[] parts=bytes(value).split(" ");
        setLabel(rateNumber[index],parts[0]);setLabel(rateUnit[index],parts[1]+"/s");
    }
    void updateScreen(JSONObject s,Changes changes){
        boolean ready=state.optBoolean("ready");
        boolean changed=!s.optString("text").equals(state.optString("text"))||!s.optString("from").equals(state.optString("from"));
        state=s;config=s.optJSONObject("config");
        if(changed&&!s.optString("text").isEmpty()){
            unread=!wide&&(!inbox||!screen.equals("home"));
            message("收到来自 "+s.optString("from")+" 的文本");
        }
        if(notice!=s.optInt("noticeID")){notice=s.optInt("noticeID");if(!s.optString("notice").isEmpty())message(s.optString("notice"));}
        if(changes.prune)core.ask("prune",null);
        if(screen.equals("settings")&&ready==s.optBoolean("ready"))return;
        if(changes.controls||(changes.structure&&!screen.equals("devices"))){
            render();return;
        }
        if(changes.slots)setLabel(slotCount,"并发文件  "+s.optInt("slots")+" / 10");
        if(changes.progress.isEmpty())return;
        updateRate(0,changes.up);updateRate(1,changes.down);
        for(Map.Entry<String,JSONObject> entry:changes.progress.entrySet()){
            Consumer<JSONObject> bind=bindings.get(entry.getKey());
            if(bind!=null)bind.accept(entry.getValue());
            if(screen.equals("detail")&&entry.getKey().equals(detail)){
                JSONArray items=entry.getValue().optJSONArray("Items");
                for(int index:changes.changedFiles){
                    Consumer<JSONObject> update=fileBindings.get(index);
                    if(update!=null)update.accept(items.optJSONObject(index));
                }
            }
        }
    }
    void refresh(){
        if(fetching||!started||isDestroyed())return;
        fetching=true;
        String requested=screen.equals("detail")?detail:"";
        core.ask("view",(s,error)->{
            if(isDestroyed())return;
            if(!error.isEmpty()){fetching=false;lastError=error;started=false;render();return;}
            JSONObject before=state;
            java.util.concurrent.CompletableFuture.supplyAsync(()->new Changes(before,s,requested))
                .whenComplete((changes,failure)->main.post(()->{
                    fetching=false;
                    if(isDestroyed())return;
                    if(!requested.equals(screen.equals("detail")?detail:"")){refresh();return;}
                    if(failure!=null){message("任务刷新失败，请稍后重试");return;}
                    updateScreen(s,changes);
                }));
        },"id",requested);
    }
    void action(String op,Runnable success,Object...args){
        if(working())return;work=true;
        if(op.equals("text"))setSendingText(true);
        core.ask(op,(value,error)->{
            work=false;if(isDestroyed())return;
            if(op.equals("text"))setSendingText(false);
            if(!error.isEmpty())message(error);else if(success!=null)success.run();
            refresh();
        },args);
    }
    boolean working(){if(work){message("正在处理，请稍候");return true;}return false;}
    @Override public void onBackPressed(){
        if(screen.equals("home"))moveTaskToBack(true);
        else go(screen.equals("detail")?previous:"home");
    }
    void go(String to){
        endEditing(root);
        if(toast!=null){root.removeView(toast);toast=null;}
        if(screen.equals("settings")){port=null;password=null;clearPass=null;}
        if(to.equals("detail"))previous=screen;
        screen=to;query="";scroll=null;render();
    }
    void message(String text){
        if(text==null||text.isEmpty()||isDestroyed())return;
        if(toast!=null)root.removeView(toast);
        TextView label=text(text,14,WHITE);label.setBackground(shape(0xff28425e,20));pad(label,18,10);
        toast=label;FrameLayout.LayoutParams lp=new FrameLayout.LayoutParams(-2,-2,Gravity.CENTER_HORIZONTAL|Gravity.BOTTOM);lp.bottomMargin=dp(18);
        root.addView(label,lp);main.postDelayed(()->root.removeView(label),3200);
    }
    GradientDrawable shape(int color,int r){
        GradientDrawable g=new GradientDrawable();g.setColor(color);g.setCornerRadius(dp(r));return g;
    }
    GradientDrawable gradient(int a,int b,int radius){
        GradientDrawable g=new GradientDrawable(GradientDrawable.Orientation.TL_BR,new int[]{a,b});g.setCornerRadius(dp(radius));return g;
    }
    void pad(View v,int x,int y){v.setPadding(dp(x),dp(y),dp(x),dp(y));}
    LinearLayout stack(boolean horizontal){
        LinearLayout row=new LinearLayout(this);row.setOrientation(horizontal?0:1);
        if(horizontal)row.setGravity(Gravity.CENTER_VERTICAL);
        return row;
    }
    LinearLayout card(){
        LinearLayout v=stack(false);GradientDrawable g=gradient(0xff172b45,0xff101f34,18);g.setStroke(dp(1),BORDER);
        v.setBackground(g);pad(v,16,16);return v;
    }
    <T extends View>T add(LinearLayout p,T v,int w,int h,float weight,int gap){
        LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(size(w),size(h),weight);
        if(p.getOrientation()==0)lp.setMarginStart(dp(gap));else lp.topMargin=dp(gap);
        if(v.getParent()instanceof ViewGroup)((ViewGroup)v.getParent()).removeView(v);
        p.addView(v,lp);return v;
    }
    <T extends View>T put(LinearLayout p,T v,int gap){return add(p,v,-1,-2,0,gap);}
    TextView text(String s,int z,int color){
        TextView t=new TextView(this);t.setTextSize(z);t.setTextColor(color);t.setText(s);t.setGravity(Gravity.CENTER_VERTICAL);t.setIncludeFontPadding(false);
        if(z>=17)t.setTypeface(Typeface.create(Typeface.DEFAULT,600,false));
        return t;
    }
    void tap(View v,Runnable run){
        v.setOnClickListener(b->{b.animate().scaleX(.97f).scaleY(.97f).setDuration(70).withEndAction(()->b.animate().scaleX(1).scaleY(1).setDuration(145)).start();run.run();});
    }
    TextView emphasis(TextView t){
        t.setTypeface(Typeface.create(Typeface.DEFAULT,600,false));return t;
    }
    void enabled(TextView t,boolean yes){
        t.setEnabled(yes);t.setAlpha(yes?1f:.43f);
    }
    Drawable glyph(String key,int size){
        Drawable g=new BitmapDrawable(getResources(),bitmap("icons/"+key+".png"));
        g.setBounds(0,0,dp(size),dp(size));return g;
    }
    // TextView anchors compound icons at the edge. Center the icon and title as a unit.
    void leading(TextView t,String key,int z){
        t.setCompoundDrawables(glyph(key,z),null,null,null);
        t.setCompoundDrawablePadding(dp(7));
        t.addOnLayoutChangeListener((v,l,top,r,b,ol,ot,or,ob)->{
            int extra=Math.max(0,(r-l-dp(z+7)-(int)Math.ceil(t.getPaint().measureText(t.getText().toString())))/2);
            if(t.getPaddingLeft()!=extra)t.setPadding(extra,0,extra,0);
        });
    }
    TextView button(String s,boolean primary,Runnable on){
        boolean small=s.equals("发送")||s.equals("复制");
        TextView v=emphasis(text(s,small?14:16,primary?NIGHT:WHITE));
        v.setGravity(Gravity.CENTER);
        v.setMaxLines(1);
        v.setAutoSizeTextTypeUniformWithConfiguration(12,small?14:16,1,android.util.TypedValue.COMPLEX_UNIT_SP);
        v.setBackground(primary?gradient(0xff8affed,0xff20dad9,14):gradient(0xff29415d,0xff182c44,14));
        v.setMinHeight(dp(small?44:48));pad(v,9,0);
        switch(s){
            case "本机设备码":leading(v,"qr",21);break;
            case "扫一扫":leading(v,"scan",21);break;
            case "发送文件":leading(v,"plus-ink-200",18);break;
            case "发送文件夹":leading(v,"folder-white-200",18);break;
            case "复制":leading(v,"copy-white-180",16);break;
            case "发送":sendCaption(v);break;
            case "连接设备":leading(v,"link2-ink-200",18);break;
            case "暂停发送":leading(v,"pause-ink",18);break;
            case "恢复任务":leading(v,"play-ink",18);break;
        }
        if(on==null)enabled(v,false);
        else if(s.equals("发送"))v.setOnClickListener(b->on.run());
        else tap(v,on);
        return v;
    }
    TextView link(String s,Runnable on){
        TextView t=text(s,16,AQUA);t.setMinHeight(dp(44));t.setMinWidth(dp(44));t.setGravity(Gravity.CENTER);tap(t,on);return t;
    }
    GradientDrawable inputShape(){
        GradientDrawable g=shape(NIGHT,12);g.setStroke(dp(1),BORDER);return g;
    }
    EditText field(String hint,String value,boolean password){
        EditText t=new EditText(this);t.setSingleLine();t.setTextSize(16);t.setTextColor(WHITE);
        t.setVerticalScrollBarEnabled(false);
        t.setIncludeFontPadding(false);t.setHintTextColor(MUTED);t.setHint(hint);
        t.setBackground(inputShape());t.setMinHeight(dp(48));pad(t,14,9);
        if(password){t.setInputType(InputType.TYPE_CLASS_TEXT|InputType.TYPE_TEXT_VARIATION_PASSWORD);t.setSaveEnabled(false);}
        t.setTypeface(Typeface.DEFAULT);t.setText(value);t.setSelection(value.length());return t;
    }
    void passwordRow(LinearLayout form,EditText field){
        LinearLayout row=put(form,stack(true),10);row.setBackground(inputShape());
        field.setBackground(null);field.setPadding(dp(14),0,0,0);
        add(row,field,0,-2,1,0);
        ImageView eye=add(row,art("icons/eye-secondary-180.png"),48,48,0,0);pad(eye,13,13);
        Runnable update=()->{
            boolean hidden=field.getTransformationMethod()!=null;
            eye.setImageBitmap(bitmap(hidden?"icons/eye-secondary-180.png":"icons/eye-off.png"));
            eye.setContentDescription(hidden?"显示密码":"隐藏密码");
        };
        update.run();
        tap(eye,()->{
            int start=field.getSelectionStart(),end=field.getSelectionEnd();
            field.setTransformationMethod(field.getTransformationMethod()==null?android.text.method.PasswordTransformationMethod.getInstance():null);
            if(start>=0&&end>=0)field.setSelection(start,end);
            update.run();
        });
    }
    void watch(EditText field,Runnable change){
        field.addTextChangedListener(new TextWatcher(){
            public void beforeTextChanged(CharSequence s,int start,int count,int after){}
            public void onTextChanged(CharSequence s,int start,int before,int count){}
            public void afterTextChanged(Editable s){change.run();}
        });
    }
    Bitmap bitmap(String name){
        Bitmap b=cache.get(name);if(b==null)try(InputStream in=getAssets().open(name)){
            b=BitmapFactory.decodeStream(in);cache.put(name,b);
        }catch(IOException ignored){}
        return b;
    }
    ImageView art(String name){
        ImageView v=new ImageView(this);v.setScaleType(ImageView.ScaleType.FIT_CENTER);v.setImageBitmap(bitmap(name));return v;
    }
    void icon(LinearLayout row,String key,String label,Runnable action){
        ImageView v=art("icons/"+key+".png");pad(v,12,12);v.setContentDescription(label);tap(v,action);add(row,v,44,44,0,0);
    }
    void render(){
        if(isDestroyed())return;
        bindings.clear();fileBindings.clear();slotCount=null;submitText=null;
        Arrays.fill(rateNumber,null);Arrays.fill(rateUnit,null);
        wide=getResources().getConfiguration().screenWidthDp>=700;
        int y=scroll==null?0:scroll.getScrollY();
        View focus=getCurrentFocus();
        boolean searching=focus!=null&&focus==filterField;
        int cursor=searching?filterField.getSelectionStart():0;
        filterField=null;
        boolean editing=focus!=null&&focus==editor;
        int caret=editing?editor.getSelectionStart():0;
        boolean retainNotice=toast!=null&&toast.getParent()==root;
        root.removeAllViews();root.setBackground(new GradientDrawable(GradientDrawable.Orientation.TOP_BOTTOM,new int[]{0xff0c1c32,NIGHT}));
        boolean dashboard=screen.equals("home");
        outer=stack(false);pad(outer,wide&&dashboard?32:18,0);
        FrameLayout.LayoutParams lp=new FrameLayout.LayoutParams(Math.min(getResources().getDisplayMetrics().widthPixels,dp(dashboard?984:760)),-1,Gravity.CENTER_HORIZONTAL);
        root.addView(outer,lp);
        if(retainNotice)root.addView(toast);
        bar=put(outer,stack(true),4);bar.setMinimumHeight(dp(52));bar.setClipToPadding(false);outer.setClipChildren(false);outer.setClipToPadding(false);
        scroll=scrollArea();add(outer,scroll,-1,0,1,8);
        body=stack(false);body.setPadding(0,0,0,dp(32));scroll.addView(body);
        boolean gate=!started||!allowed()||!state.optBoolean("ready")&&!screen.equals("settings");
        if(gate||screen.equals("home")){
            add(bar,art("brand/mark@2x.png"),30,16,0,0);
            add(bar,one("FileTransfer",getResources().getConfiguration().screenWidthDp<360?17:21,WHITE),0,48,1,8);
            if(!gate){
                icon(bar,"monitor-smartphone-white-180","设备管理",()->go("devices"));
                icon(bar,"history-white-180","历史记录",()->go("history"));
                icon(bar,"settings-white-180","本机设置",()->go("settings"));
            }
        }else{
            // Extend the whole navigation bar so the back arrow retains its full hit target.
            ((LinearLayout.LayoutParams)bar.getLayoutParams()).setMarginStart(-dp(12));
            icon(bar,"back","返回",this::onBackPressed);
            add(bar,text(screen.equals("devices")?"设备管理":screen.equals("settings")?"本机设置":screen.equals("history")?"历史记录":"任务详情",21,WHITE),0,48,1,-2);
        }
        if(gate){
            put(body,text("管理访问权限",24,WHITE),38);
            put(body,text(lastError.isEmpty()?"正在检查访问权限…":lastError,15,MUTED),14);
            if(!allowed())put(body,button("允许访问所有文件",true,this::storageSettings),22);
            if(started&&allowed())put(body,button("本机设置",false,()->go("settings")),16);
            put(body,button("重新检查",false,()->{if(started)activate();else recreate();}),14);
        }else switch(screen){
            case "devices":devices();break;
            case "history":history();break;
            case "settings":settings();break;
            case "detail":details();break;
            default:home();
        }
        if(foreground&&modal==null&&editing&&screen.equals("home")&&editor.isAttachedToWindow()){
            editor.requestFocus();editor.setSelection(Math.max(0,Math.min(caret,editor.length())));
        }
        if(foreground&&modal==null&&searching&&filterField!=null){
            filterField.requestFocus();filterField.setSelection(Math.min(filterField.length(),Math.max(0,cursor)));
        }
        ScrollView saved=scroll;scroll.post(()->saved.scrollTo(0,y));
    }
    JSONObject target(){
        for(JSONObject d:list("devices"))if(d.optString("ID").equals(state.optString("selected")))return d;
        return null;
    }
    List<JSONObject> list(String key){return objects(state.optJSONArray(key));}
    List<JSONObject> objects(JSONArray array){
        List<JSONObject> items=new ArrayList<>();
        if(array!=null)for(int i=0;i<array.length();i++)if(array.optJSONObject(i)!=null)items.add(array.optJSONObject(i));
        return items;
    }
    String bytes(long b){
        double v=b;for(String u:new String[]{"B","KB","MB","GB","TB"}){
            if(v<1024||u.equals("TB"))return String.format(Locale.ROOT,v==0||u.equals("B")?"%.0f %s":"%.1f %s",v,u);
            v/=1024;
        }return "";
    }
    void copy(String value){
        getSystemService(android.content.ClipboardManager.class).setPrimaryClip(ClipData.newPlainText("FileTransfer",value));message("已复制");
    }
    TextView one(String title,int font,int color){
        TextView t=text(title,font,color);t.setSingleLine();t.setEllipsize(TextUtils.TruncateAt.END);return t;
    }
    LinearLayout device(String image,String name,boolean selector){
        LinearLayout v=stack(false);v.setGravity(Gravity.CENTER);
        int h=wide?150:91;
        FrameLayout avatar=add(v,new FrameLayout(this),-1,h,0,0);
        avatar.setClipChildren(false);v.setClipChildren(false);
        TransferMotion halo=new TransferMotion(this,TransferMotion.HALO);
        halo.bitmap=bitmap("effects/halo-cyan-236.png");
        avatar.addView(halo,new FrameLayout.LayoutParams(dp(wide?176:106),dp(wide?48:29),Gravity.BOTTOM|Gravity.CENTER_HORIZONTAL));
        halo.setTranslationY(dp(wide?13:8));
        avatar.addView(art(image),new FrameLayout.LayoutParams(dp(h),dp(h),Gravity.CENTER));
        TextView label=emphasis(one(name,wide?17:13,WHITE));label.setGravity(Gravity.CENTER);
        if(selector){label.setCompoundDrawables(null,null,glyph("chevron-down-white-180",13),null);label.setCompoundDrawablePadding(dp(2));}
        add(v,label,-2,-2,0,7);return v;
    }
    int avatarWidth(){
        int width=getResources().getConfiguration().screenWidthDp;
        return Math.min(wide?200:100,(width-(wide?64:36))*26/100);
    }
    TransferMotion stream(boolean out,boolean in,boolean detail,boolean other){
        TransferMotion v=new TransferMotion(this,detail?TransferMotion.DETAIL:TransferMotion.HERO);
        v.sending=out;v.receiving=in;v.other=other;
        v.bitmap=bitmap("effects/flow-wave.png");
        return v;
    }
    EditText editor;
    TextView submitText;
    boolean sendAvailable,sendingText;
    void setSendingText(boolean pending){
        sendingText=pending;
        if(submitText!=null){sendCaption(submitText);updateSend();}
    }
    // Inline icon and text form one centered run, including after a label change.
    void sendCaption(TextView button){
        String title=sendingText?"发送中":"发送";
        SpannableStringBuilder label=new SpannableStringBuilder("\uFFFC\u2002"+title);
        label.setSpan(new android.text.style.ImageSpan(glyph("send-ink-200",16),
            android.text.style.DynamicDrawableSpan.ALIGN_CENTER),0,1,Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
        button.setContentDescription(title);
        button.setText(label);
    }
    void updateSend(){
        if(submitText!=null)enabled(submitText,!sendingText&&sendAvailable&&editor.length()>0);
    }
    void home(){
        LinearLayout status=put(body,stack(true),0);
        add(status,new View(this),8,8,0,0).setBackground(shape(AQUA,4));
        add(status,one("本机就绪",13,MUTED),0,44,1,7);
        TextView addr=add(status,text(endpoint(),13,MUTED),-2,44,0,0);
        addr.setCompoundDrawables(glyph("copy-muted",16),null,null,null);addr.setCompoundDrawablePadding(dp(7));
        tap(addr,()->copy(endpoint()));
        JSONObject d=target();boolean online=d!=null&&d.optBoolean("Online");
        String id=state.optString("selected");
        long up=0,down=0;boolean sending=false,receiving=false,other=false;
        for(JSONObject j:list("tasks"))if("传输中".equals(j.optString("State"))){
            if(j.optBoolean("Sent")){
                if(id.equals(j.optString("Peer"))){sending=true;up+=j.optLong("Rate");}
            }else{
                receiving=true;down+=j.optLong("Rate");other|=!id.equals(j.optString("Peer"));
            }
        }
        FrameLayout hero=add(body,new FrameLayout(this),-1,wide?230:148,0,10);
        TransferMotion flow=stream(sending,receiving,false,other&&!sending);
        hero.addView(flow,-1,-1);
        LinearLayout row=stack(true);hero.addView(row,-1,-1);
        int deviceWidth=avatarWidth();
        add(row,device(tablet()?"device/android-tablet.png":"device/android-phone.png",tablet()?"我的平板":"我的手机",false),deviceWidth,-2,0,0);
        LinearLayout center=add(row,stack(false),0,-2,1,0);center.setGravity(Gravity.CENTER);
        if(!sending&&!receiving){
            TextView t=text(online?"已连接":d==null?"未选择":"已离线",17,online?AQUA:WHITE);
            t.setGravity(Gravity.CENTER);add(center,t,-2,-2,0,0);
            if(online)for(JSONObject job:list("tasks")){
                if(!id.equals(job.optString("Peer")))continue;
                long age=System.currentTimeMillis()-job.optLong("Finished");
                if("传输完成".equals(job.optString("State"))&&age>=0&&age<4000){
                    t.setText("传输完成");t.setTextColor(TransferMotion.GREEN);
                    t.postDelayed(()->t.setText("已连接"),4000-age);
                }
                break;
            }
            if(d!=null&&!online){
                add(center,link("重新连接",()->manual(d)),-2,44,0,4);
            }
            center.setTranslationY(-dp(wide?28:32));
        }else{
            LinearLayout rates=put(center,stack(true),0);
            for(boolean send:new boolean[]{true,false})if(!other||sending||!send){
                LinearLayout rate=add(rates,stack(false),0,-2,1,!send&&(!other||sending)?(wide?18:3):0);
                rate.setGravity(Gravity.CENTER);
                TextView direction=text(send?"发送":"接收",wide?15:12,send?AQUA:VIOLET);
                direction.setCompoundDrawables(glyph(send?"arrow-up-right-cyan-210":"arrow-down-left-violet-210",14),null,null,null);
                add(rate,direction,-2,-2,0,0);
                String[] parts=bytes(send?up:down).split(" ");
                LinearLayout value=add(rate,stack(true),-2,-2,0,1);
                value.setGravity(Gravity.BOTTOM);
                int numberSize=wide?32:18;
                TextView number=add(value,one(parts[0],numberSize,WHITE),-2,wide?39:23,0,0);
                number.setAutoSizeTextTypeUniformWithConfiguration(12,numberSize,1,android.util.TypedValue.COMPLEX_UNIT_SP);
                rateNumber[send?0:1]=number;
                rateUnit[send?0:1]=add(value,text(parts[1]+"/s",wide?13:9,MUTED),-2,-2,0,3);
            }
            if(other)add(center,text("来自其他设备",11,VIOLET),-2,-2,0,3);
            center.setTranslationY(-dp(wide?64:39));
        }
        LinearLayout right=add(row,device(d==null?"device/generic.png":d.optString("Image"),d==null?"选择设备":d.optString("Name"),true),deviceWidth,-2,0,0);
        tap(right,()->go("devices"));
        row=put(body,stack(true),12);
        add(row,button("发送文件",true,online?()->sources(id):null),0,48,1,0);
        add(row,button("发送文件夹",false,online?()->choose(TREE,id):null),0,48,1,12);
        LinearLayout texts=put(body,stack(wide),12);
        if(wide||inbox)unread=false;
        if(wide||!inbox)add(texts,textBox(false,id,online),wide?0:-1,-2,wide?1:0,0);
        if(wide||inbox)add(texts,textBox(true,id,online),wide?0:-1,-2,wide?1:0,wide?14:0);
        row=put(body,stack(true),6);
        add(row,text("传输队列",17,WHITE),0,44,1,0);
        slotCount=add(row,text("并发文件  "+state.optInt("slots")+" / 10",13,MUTED),-2,44,0,0);
        List<JSONObject> tasks=list("tasks");if(tasks.isEmpty()){
            LinearLayout empty=put(body,card(),12);pad(empty,16,0);
            add(empty,text("暂无传输任务",13,MUTED),-1,65,0,0).setGravity(Gravity.CENTER);
        }
        for(int i=0;i<Math.min(100,tasks.size());i++)job(tasks.get(i));
        root.setOnDragListener((v,event)->drop(event));
    }
    LinearLayout textBox(boolean incoming,String id,boolean online){
        LinearLayout v=card(),row=put(v,stack(true),0);pad(v,13,13);
        for(boolean b:new boolean[]{false,true})if(!wide||b==incoming){
            TextView tab=text(b?(unread?"接收文本 •":"接收文本"):"发送文本",16,incoming==b?(b?VIOLET:AQUA):MUTED);
            tab.setTypeface(Typeface.create(Typeface.DEFAULT,500,false));
            if(wide){
                tab.setCompoundDrawables(glyph(b?"arrow-down-left-violet-210":"arrow-up-right-cyan-210",17),null,null,null);
                tab.setCompoundDrawablePadding(dp(6));
            }else{
                if(incoming==b)tab.setBackground(new InsetDrawable(shape(BORDER,10),0,dp(4),0,dp(4)));
                pad(tab,12,0);
                tap(tab,()->{endEditing(root);inbox=b;render();});
            }
            add(row,tab,-2,44,0,b&&!wide?5:0);
        }
        String msg=state.optString("text");
        if(incoming){
            TextView t=text(msg.isEmpty()?"最新收到的文本将显示在这里":msg,16,msg.isEmpty()?MUTED:WHITE);
            t.setTextIsSelectable(true);t.setGravity(Gravity.TOP);pad(t,20,20);
            ScrollView box=add(v,scrollArea(),-1,104,0,9);box.setBackground(inputShape());box.addView(t);
        }else{
            if(editor==null){
                editor=field("输入要发送的文本",draft,false);editor.setSingleLine(false);editor.setMinLines(3);editor.setGravity(Gravity.TOP);
                editor.setInputType(InputType.TYPE_CLASS_TEXT|InputType.TYPE_TEXT_FLAG_MULTI_LINE);pad(editor,20,20);watch(editor,this::updateSend);
            }
            add(v,editor,-1,104,0,9);
        }
        row=put(v,stack(true),9);
        add(row,one(incoming?(msg.isEmpty()?"仅显示最新一条":"来自 "+state.optString("from")):"保留换行，发送全部内容",13,MUTED),0,44,1,0);
        Runnable send=()->{
            String value=editor.getText().toString();if(value.isEmpty()){message("请输入文本");return;}
            action("text",()->message("已送达"),"id",id,"text",value);
        };
        TextView submit=add(row,button(incoming?"复制":"发送",!incoming,incoming?(msg.isEmpty()?null:()->copy(msg)):(online?send:null)),96,44,0,6);
        if(!incoming){submitText=submit;sendAvailable=online;updateSend();}
        return v;
    }
    String title(JSONObject j){return j.optString("Title");}
    boolean ended(JSONObject j){return Arrays.asList("传输完成","传输失败").contains(j.optString("State"));}
    int tint(JSONObject j){switch(j.optString("State")){case "传输完成":return TransferMotion.GREEN;case "传输中":return j.optBoolean("Sent")?TransferMotion.CYAN:TransferMotion.VIOLET;case "传输失败":return RED;default:return 0xffffd58e;}}
    String cover(JSONObject j){List<JSONObject> files=objects(j.optJSONArray("Items"));return files.isEmpty()?"file/generic.png":files.get(0).optString("Image");}
    void finishBurst(View anchor,long time,boolean atEnd){
        long elapsed=System.currentTimeMillis()-time;
        if(time<=0||elapsed<0||elapsed>=600)return;
        TransferMotion burst=new TransferMotion(this,TransferMotion.BURST);
        burst.finished=time;
        burst.anchor=anchor;
        burst.end=atEnd;
        root.addView(burst,dp(44),dp(44));
        burst.postDelayed(()->root.removeView(burst),600-elapsed);
    }
    void progress(TransferMotion m,float value,boolean active){
        if(m.progress==value)return;
        m.progress=value;m.active=active&&value>0&&value<1;m.invalidate();
    }
    TransferMotion meter(LinearLayout v,JSONObject j){
        return meter(v,j,fraction(j),"传输中".equals(j.optString("State")),"传输完成".equals(j.optString("State"))?j.optLong("Finished"):0);
    }
    TransferMotion meter(LinearLayout v,JSONObject j,float value,boolean active,long finished){
        TransferMotion m=add(v,new TransferMotion(this,TransferMotion.BAR),-1,12,0,5);
        m.color=tint(j);m.progress=value;m.active=active&&value>0&&value<1;finishBurst(m,finished,true);return m;
    }
    float fraction(JSONObject j){
        if("传输完成".equals(j.optString("State")))return 1;
        return (float)Math.min(1,j.optDouble("Bytes",0)/Math.max(1,j.optDouble("Total",0)));
    }
    CharSequence jobSubtitle(JSONObject j){
        String size=bytes(j.optLong("Bytes"))+(ended(j)?"":" / "+bytes(j.optLong("Total")));
        if("传输中".equals(j.optString("State")))size=bytes(j.optLong("Rate"))+"/s";
        SpannableStringBuilder value=new SpannableStringBuilder(j.optString("Name")+" · "+size);
        if(j.optBoolean("Album"))value.append("  相册",new android.text.style.ForegroundColorSpan(AQUA),Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
        return value;
    }
    void job(JSONObject j){
        LinearLayout v=put(body,card(),12),r=put(v,stack(true),0);pad(v,14,14);
        add(r,art(cover(j)),46,46,0,0);
        LinearLayout group=add(r,stack(false),0,-2,1,12);
        LinearLayout line=put(group,stack(true),0);
        add(line,emphasis(one(title(j),16,WHITE)),0,-2,1,0);
        String status=j.optString("State");
        TextView percent=add(line,text(status.equals("传输中")?(int)(100*fraction(j))+"%":status,13,tint(j)),-2,-2,0,5);
        LinearLayout info=put(group,stack(true),6);
        TransferMotion arrow=add(info,new TransferMotion(this,TransferMotion.ICON),20,20,0,0);
        arrow.bitmap=bitmap(j.optBoolean("Sent")?"icons/arrow-up-right-cyan-210.png":"icons/arrow-down-left-violet-210.png");
        arrow.color=tint(j);arrow.active=status.equals("传输中");
        if(status.equals("传输完成"))finishBurst(arrow,j.optLong("Finished"),false);
        TextView subtitle=one("",13,MUTED);subtitle.setText(jobSubtitle(j));
        subtitle.setEllipsize(TextUtils.TruncateAt.MIDDLE);
        add(info,subtitle,0,-2,1,4);
        if(!ended(j)){
            TransferMotion bar=meter(group,j);
            bindings.put(j.optString("ID"),next->{
                if(arrow.active)setLabel(percent,(int)(100*fraction(next))+"%");
                CharSequence line2=jobSubtitle(next);
                if(!TextUtils.equals(line2,subtitle.getText()))subtitle.setText(line2);
                progress(bar,fraction(next),arrow.active);
            });
        }
        add(r,art("icons/chevron-right-secondary-180.png"),14,16,0,6);
        tap(v,()->{detail=j.optString("ID");go("detail");refresh();});
        if(ended(j))v.setOnLongClickListener(view->{remove(j.optString("ID"));return true;});
    }
    void remove(String id){
        new AlertDialog.Builder(this).setTitle(id.isEmpty()?"清空已结束任务？":"删除这条记录？").setMessage("保留已保存的文件和照片。").setNegativeButton("取消",null)
            .setPositiveButton("确定",(d,b)->action("delete",()->{if(screen.equals("detail"))go(previous);},"id",id)).show();
    }
    EditText filterField;
    void search(String hint,Runnable renderList){
        LinearLayout line=put(body,stack(true),body.getChildCount()==0?0:12);line.setBackground(inputShape());
        add(line,art("icons/search-secondary-180.png"),18,18,0,14);
        EditText q=filterField=field(hint,query,false);q.setBackground(null);pad(q,10,9);add(line,q,0,-2,1,0);
        ImageView clear=add(line,art("icons/clear.png"),44,44,0,0);pad(clear,12,12);
        clear.setContentDescription("清除搜索");tap(clear,()->q.setText(""));
        clear.setVisibility(query.isEmpty()?View.GONE:View.VISIBLE);
        int heading=body.getChildCount();
        watch(q,()->{
            if(filterField!=q)return;
            query=q.getText().toString();
            clear.setVisibility(query.isEmpty()?View.GONE:View.VISIBLE);
            body.removeViews(heading,body.getChildCount()-heading);
            bindings.clear();renderList.run();scroll.scrollTo(0,0);
        });
        q.setImeOptions(EditorInfo.IME_ACTION_SEARCH);
        q.setOnEditorActionListener((v,a,k)->{
            endEditing(root);return true;
        });
        renderList.run();
    }
    void history(){
        add(bar,link("清空",()->remove("")),-2,44,0,0);search("搜索文件或设备",this::historyRows);
    }
    void historyRows(){
        String last="";for(JSONObject j:list("tasks")){
            if(!(title(j)+j.optString("Name")).toLowerCase(Locale.ROOT).contains(query.trim().toLowerCase(Locale.ROOT)))continue;
            String date=DateFormat.format("yyyy 年 M 月 d 日",j.optLong("Created")).toString();
            if(!last.equals(date)){put(body,text(android.text.format.DateUtils.isToday(j.optLong("Created"))?"今天":date,17,WHITE),18);last=date;}
            job(j);
        }
        if(last.isEmpty())put(body,text(query.isEmpty()?"暂无历史记录":"暂无匹配记录",15,MUTED),50).setGravity(Gravity.CENTER);
    }
    void details(){
        for(JSONObject j:list("tasks"))if(j.optString("ID").equals(detail)){
            String status=j.optString("State");
            boolean sent=j.optBoolean("Sent"),active=status.equals("传输中"),done=status.equals("传输完成");
            String image="device/generic.png";
            for(JSONObject d:list("devices"))if(d.optString("ID").equals(j.optString("Peer")))image=d.optString("Image");
            FrameLayout hero=add(body,new FrameLayout(this),-1,wide?230:148,0,0);
            hero.addView(stream(active&&sent,active&&!sent,true,false),-1,-1);
            LinearLayout pair=stack(true);hero.addView(pair,-1,-1);
            add(pair,device(cover(j),title(j),false),avatarWidth(),-2,0,0);
            add(pair,new Space(this),0,1,1,0);
            add(pair,device(image,j.optString("Name"),false),avatarWidth(),-2,0,0);
            put(body,text(active?(sent?"正在发送":"正在接收"):status,21,tint(j)),16).setGravity(Gravity.CENTER);
            if(!j.optString("Reason").isEmpty())put(body,text(j.optString("Reason"),14,RED),8).setGravity(Gravity.CENTER);
            TextView speed=active?put(body,text(bytes(j.optLong("Rate"))+"/s",14,MUTED),8):null;
            if(active)speed.setGravity(Gravity.CENTER);
            if(done&&!sent){
                boolean album=j.optBoolean("Album");
                put(body,text(album?"已保存到系统相册":"已保存至 "+j.optString("Folder"),13,MUTED),8).setGravity(Gravity.CENTER);
                put(body,button(album?"查看照片":"查看文件",true,()->viewReceived(j)),12);
            }else if(sent&&(active||status.equals("排队中")))put(body,button("暂停发送",true,()->action("pause",null,"id",detail)),12);
            else if(status.equals("已暂停")&&!sent)put(body,text("等待发送方继续",15,MUTED),12);
            else if(Arrays.asList("传输失败","已暂停","传输中断").contains(status))
                put(body,button("恢复任务",true,()->action("resume",null,"id",detail)),12);
            List<JSONObject> files=objects(j.optJSONArray("Items"));
            boolean directory=!files.isEmpty()&&files.get(0).optBoolean("Dir");
            put(body,text(directory?"文件夹进度":"传输进度",17,WHITE),18);
            LinearLayout progress=put(body,card(),10),amount=put(progress,stack(true),0);
            TextView total=add(amount,text(bytes(j.optLong("Bytes"))+" / "+bytes(j.optLong("Total")),15,WHITE),0,-2,1,0);
            TextView percent=add(amount,text((int)(100*fraction(j))+"%",15,WHITE),-2,-2,0,5);
            TransferMotion overall=meter(progress,j);
            bindings.put(detail,next->{
                setLabel(speed,bytes(next.optLong("Rate"))+"/s");
                setLabel(total,bytes(next.optLong("Bytes"))+" / "+bytes(next.optLong("Total")));
                setLabel(percent,(int)(100*fraction(next))+"%");
                progress(overall,fraction(next),active);
            });
            put(body,text((sent?"发送至 ":"接收自 ")+j.optString("Name")+"  ·  "+DateFormat.format("yyyy 年 M 月 d 日 HH:mm",j.optLong("Created")),13,MUTED),12);
            for(int index=0;index<files.size();index++){
                JSONObject item=files.get(index);
                LinearLayout v=put(body,card(),12),r=put(v,stack(true),0);pad(v,14,12);
                add(r,art(item.optString("Image")),38,38,0,0);
                LinearLayout meta=add(r,stack(false),0,-2,1,10);
                String local=item.optString("Local");
                put(meta,text(!sent&&!local.isEmpty()?local:item.optString("Path"),15,WHITE),0);
                boolean dir=item.optBoolean("Dir"),complete=done||item.optBoolean("Done");
                long size=item.optLong("Size");
                TextView sizeLabel=dir?null:put(meta,text(bytes(complete?size:item.optLong("Offset"))+" / "+bytes(size),13,MUTED),3);
                TransferMotion fileBar=!dir&&!complete&&size>0
                    ?meter(meta,j,(float)item.optLong("Offset")/size,active&&item.optLong("Offset")>0,0):null;
                TextView fileState=add(r,text(complete?(dir?"已创建":"传输完成"):status,13,MUTED),-2,-2,0,6);
                if(!complete)fileBindings.put(index,file->{
                    boolean finished=file.optBoolean("Done");
                    long offset=finished?size:file.optLong("Offset");
                    if(finished)setLabel(fileState,dir?"已创建":"传输完成");
                    if(!dir){
                        setLabel(sizeLabel,bytes(offset)+" / "+bytes(size));
                    }
                    if(fileBar!=null){
                        if(finished)fileBar.setVisibility(View.GONE);
                        else progress(fileBar,(float)offset/size,active);
                    }
                });
            }
            if(ended(j))put(body,link("删除记录",()->remove(detail)),12).setTextColor(WHITE);
            break;
        }
    }
    boolean locating;
    void viewReceived(JSONObject task){
        if(task.optBoolean("Album")){
            try{
                String saved=getSharedPreferences("albums",0).getString(task.optString("ID")+".0",null);
                if(saved==null)throw new FileNotFoundException();
                startActivity(new Intent(Intent.ACTION_VIEW,Uri.parse(saved)).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION));
            }catch(Exception e){message("请在系统相册中查看");}
            return;
        }
        if(locating)return;
        locating=true;
        String id=task.optString("ID");
        core.ask("location",(location,error)->{
            locating=false;
            if(!foreground||!screen.equals("detail")||!detail.equals(id)||isDestroyed())return;
            if(!error.isEmpty()){message(error);return;}
            openReceivedDirectory(location.optString("Directory"));
        },"id",id);
    }
    void openReceivedDirectory(String path){
        Uri uri;
        try{
            String base=Environment.getExternalStorageDirectory().getCanonicalPath()+"/";
            File folder=new File(path).getCanonicalFile();
            if(!folder.getPath().startsWith(base)||!folder.isDirectory()||!folder.canRead())
                throw new FileNotFoundException();
            uri=DocumentsContract.buildDocumentUri("com.android.externalstorage.documents",
                "primary:"+folder.getPath().substring(base.length()));
        }catch(IOException|SecurityException e){
            message("接收目录已被移动、删除或无法访问");return;
        }
        try{
            startActivity(new Intent(Intent.ACTION_VIEW).setDataAndType(uri,DocumentsContract.Document.MIME_TYPE_DIR));
        }catch(ActivityNotFoundException|SecurityException unsupported){
            try{
                // No result callback: browsing cannot select a new destination or send a file.
                startActivity(new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE)
                    .setType("*/*").putExtra(DocumentsContract.EXTRA_INITIAL_URI,uri));
            }catch(ActivityNotFoundException|SecurityException unavailable){
                message("请在文件管理器中打开 "+path);
            }
        }
    }
    void devices(){
        add(bar,link("添加设备",()->manual(null)),-2,44,0,0);
        LinearLayout row=put(body,stack(true),6);
        add(row,button("本机设备码",false,this::localCode),0,52,1,0);
        add(row,button("扫一扫",false,()->camera(true)),0,52,1,12);
        search("搜索设备名称或 IP",this::deviceRows);
    }
    void deviceRows(){
        int total=0;
        for(boolean online:new boolean[]{true,false}){
            List<JSONObject> group=new ArrayList<>();
            for(JSONObject d:list("devices"))if(d.optBoolean("Online")==online&&(d.optString("Name")+d.optString("Addr")).toLowerCase(Locale.ROOT).contains(query.trim().toLowerCase(Locale.ROOT)))group.add(d);
            total+=group.size();
            if(!group.isEmpty())put(body,text((online?"在线":"离线")+" · "+group.size(),17,WHITE),18);
            for(JSONObject d:group){
                LinearLayout v=put(body,card(),10),r=put(v,stack(true),0);
                String id=d.optString("ID");
                add(r,art(d.optString("Image")),46,46,0,0);
                LinearLayout col=add(r,stack(false),0,-2,1,10);
                put(col,emphasis(one(d.optString("Name"),16,WHITE)),0);
                put(col,one(d.optString("Addr"),13,MUTED),4);
                if(id.equals(state.optString("selected")))add(r,art("icons/check-aqua.png"),20,44,0,4).setContentDescription("已选择");
                add(r,link(online?"断开":"重连",()->{
                    if(online)new AlertDialog.Builder(this).setTitle("断开连接？").setMessage("正在传输的任务将保留断点。").setNegativeButton("取消",null).setPositiveButton("断开",(o,i)->action("disconnect",null,"id",id)).show();
                    else manual(d);
                }),-2,44,0,3).setTextColor(WHITE);
                tap(v,()->action("select",()->go("home"),"id",id));
            }
        }
        if(total==0)put(body,text(query.isEmpty()?"暂无设备，扫码或输入对方地址建立连接":"暂无匹配设备",14,MUTED),24).setGravity(Gravity.CENTER);
        put(body,text("本机地址",17,WHITE),24);
        LinearLayout local=put(body,card(),12);pad(local,16,5);
        LinearLayout row=put(local,stack(true),0);
        String value=endpoint();
        tap(add(row,one(value,16,WHITE),0,44,1,0),()->copy(value));
        copyAddress(row,value);
        put(body,text("已连接 "+onlineCount()+" / 1000 · 选择设备后返回主页",13,MUTED),12);
    }
    int onlineCount(){
        int n=0;for(JSONObject d:list("devices"))if(d.optBoolean("Online"))n++;return n;
    }
    void copyAddress(LinearLayout row,String value){
        ImageView copy=add(row,art("icons/copy-white-180.png"),44,44,0,0);
        pad(copy,12,12);copy.setContentDescription("复制地址");tap(copy,()->copy(value));
    }
    void closeDialog(){if(modal!=null){Dialog d=modal;modal=null;d.dismiss();}if(scanner!=null){scanner.stop();scanner=null;}}
    LinearLayout sheet(String title){
        endEditing(root);
        closeDialog();
        ScrollView sv=scrollArea();
        focusPage(sv);
        Dialog d=new Dialog(this){
            @Override public boolean dispatchTouchEvent(MotionEvent event){
                dismissOutside(sv,event);
                return super.dispatchTouchEvent(event);
            }
            @Override public void dismiss(){
                endEditing(sv);
                super.dismiss();
            }
        };
        modal=d;d.requestWindowFeature(Window.FEATURE_NO_TITLE);
        LinearLayout c=stack(false);pad(c,24,wide?24:10);
        GradientDrawable bg=gradient(0xff0c1c32,NIGHT,24);
        if(!wide){
            float r=dp(24);bg.setCornerRadii(new float[]{r,r,r,r,0,0,0,0});
            FrameLayout grip=put(c,new FrameLayout(this),0);View handle=new View(this);handle.setBackground(shape(0xff536881,2));
            grip.addView(handle,new FrameLayout.LayoutParams(dp(39),dp(4),Gravity.CENTER));
        }
        c.setBackground(bg);sv.addView(c);d.setContentView(sv);
        LinearLayout titleRow=put(c,stack(true),wide?0:10);
        add(titleRow,text(title,21,WHITE),0,-2,1,0);
        if(title.equals("添加设备"))add(titleRow,link("取消",()->{if(!work)closeDialog();}),-2,44,0,0).setTextColor(WHITE);
        d.setOnDismissListener(z->{if(modal==d){modal=null;if(scanner!=null){scanner.stop();scanner=null;}}});
        d.show();
        Window w=d.getWindow();w.setBackgroundDrawable(new ColorDrawable(Color.TRANSPARENT));
        w.setLayout(wide?dp(488):WindowManager.LayoutParams.MATCH_PARENT,-2);
        w.setGravity(wide?Gravity.CENTER:Gravity.BOTTOM);w.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE|WindowManager.LayoutParams.SOFT_INPUT_STATE_HIDDEN);
        return c;
    }
    void manual(JSONObject device){
        LinearLayout v=sheet("添加设备");String[] addr=(device==null?":9000":device.optString("Addr")).split(":");
        put(v,text("IP 地址",16,WHITE),10);
        EditText host=put(v,field("请输入对方 IP",addr[0],false),10);
        put(v,text("端口",16,WHITE),12);
        EditText p=put(v,field("端口",addr[addr.length-1],false),10);p.setInputType(InputType.TYPE_CLASS_NUMBER);
        put(v,text("连接密码（选填）",16,WHITE),12);
        EditText key=field("对方未设置密码时留空","",true);passwordRow(v,key);
        TextView info=put(v,text("仅保存设备地址，不保存对方密码",13,MUTED),12);
        Dialog window=modal;
        TextView connect=put(v,button("连接设备",true,()->{
            if(work)return;work=true;info.setText("正在连接…");window.setCancelable(false);
            core.ask("connect",(result,err)->{
                work=false;window.setCancelable(true);
                if(err.isEmpty()){key.setText("");closeDialog();go("home");refresh();message("已连接设备");}
                else{info.setText(err);info.setTextColor(RED);}
            },"ip",host.getText().toString(),"port",p.getText().toString(),"secret",key.getText().toString());
        }),16);
        Runnable validate=()->enabled(connect,!host.getText().toString().trim().isEmpty()&&p.length()>0);
        watch(host,validate);watch(p,validate);validate.run();
    }
    void localCode(){
        addresses();
        LinearLayout v=sheet("本机设备码");Dialog d=modal;
        boolean secure=state.optBoolean("password");
        if(secure)d.getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        EditText pw=field("已保存的本机密码","",true);
        TextView info=text(secure?"设备码包含密码，请仅向可信设备展示":"正在生成…",14,MUTED);
        if(secure)passwordRow(v,pw);
        put(v,info,13);
        Runnable show=()->{
            String value=pw.getText().toString();pw.setText("");
            core.ask("code",(result,error)->{
                if(d!=modal)return;
                if(!error.isEmpty()){info.setText(error);info.setTextColor(RED);return;}
                v.removeAllViews();put(v,text("本机设备码",21,WHITE),0);
                byte[] b=Base64.decode(result.optString("image"),Base64.DEFAULT);
                ImageView image=new ImageView(this);image.setImageBitmap(BitmapFactory.decodeByteArray(b,0,b.length));
                image.setContentDescription("设备二维码");add(v,image,-1,232,0,18);
                put(v,text(endpoint(),18,WHITE),15).setGravity(Gravity.CENTER);
                put(v,text(secure?"含连接密码，仅向可信设备展示":"使用 FileTransfer 扫一扫连接",14,MUTED),10).setGravity(Gravity.CENTER);
                put(v,button("关闭",false,this::closeDialog),18);
            },"ip",ip(),"secret",value,"paths",new JSONArray(ips));
        };
        if(secure)put(v,button("显示设备码",true,show),14);else show.run();
        put(v,link("取消",this::closeDialog),10);
    }
    boolean cameraGranted(){return checkSelfPermission(Manifest.permission.CAMERA)==PackageManager.PERMISSION_GRANTED;}
    void camera(boolean scan){
        enterScan=scan;closeDialog();
        if(cameraGranted()){if(scan){enterScan=false;startCamera();}return;}
        if(getPreferences(0).getBoolean("askedCamera",false)){
            startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,Uri.parse("package:"+getPackageName())));return;
        }
        getPreferences(0).edit().putBoolean("askedCamera",true).apply();
        requestPermissions(new String[]{Manifest.permission.CAMERA},CAMERA);
    }
    public void onRequestPermissionsResult(int req,String[] names,int[] grants){
        super.onRequestPermissionsResult(req,names,grants);
        if(req!=CAMERA)return;
        if(!cameraGranted()){enterScan=false;message("相机权限未开启，可手动添加设备");}
        else if(enterScan){enterScan=false;startCamera();}
        if(!enterScan&&screen.equals("settings"))render();
    }
    void startCamera(){
        LinearLayout v=sheet("扫一扫");
        scanner=new ScannerView(this,this::scanResult);
        int side=Math.min(280,getResources().getConfiguration().screenWidthDp-48);
        FrameLayout frame=add(v,new FrameLayout(this),side,side,0,16);
        ((LinearLayout.LayoutParams)frame.getLayoutParams()).gravity=Gravity.CENTER_HORIZONTAL;
        frame.setBackground(shape(NIGHT,22));frame.setClipToOutline(true);
        frame.addView(scanner,-1,-1);
        GradientDrawable border=shape(0,22);border.setStroke(dp(2),AQUA);frame.setForeground(border);
        put(v,text("将 FileTransfer 设备码放入框内",14,MUTED),12).setGravity(Gravity.CENTER);
        put(v,button("取消",false,this::closeDialog),16);
    }
    void scanResult(String code){
        if(scanner==null)return;
        closeDialog();
        if(code==null){message("相机不可用，请手动添加设备");return;}
        LinearLayout box=sheet("正在读取设备码…");modal.setCancelable(false);
        core.ask("scan",(v,e)->{
            closeDialog();refresh();
            if(e.isEmpty()){go("home");message("扫码成功，已选中设备");}
            else{
                LinearLayout fail=sheet("未连接");put(fail,text(e,15,MUTED),12);
                put(fail,button("重新扫描",true,this::startCamera),14);
                put(fail,link("返回设备管理",this::closeDialog),6);
            }
        },"text",code);
    }
    void settings(){
        if(port==null){
            folder=config.optString("Folder",downloads());address=ip();
            port=field("监听端口",config.optString("Port","9000"),false);port.setInputType(InputType.TYPE_CLASS_NUMBER);
            password=field(state.optBoolean("password")?"已设置，留空保持不变":"未设置","",true);
            clearPass=new CheckBox(this);clearPass.setText("移除本机密码");clearPass.setTextColor(MUTED);
        }
        add(bar,link("保存",()->{
            String secret=password.getText().toString();
            action("apply",()->{lastError="";go("home");message("设置已保存");},"port",port.getText().toString(),"folder",folder,"address",address,"secret",clearPass.isChecked()?"":secret.isEmpty()?null:secret);
        }),-2,48,0,0);
        LinearLayout info=put(body,card(),0);
        info.setOrientation(LinearLayout.HORIZONTAL);info.setGravity(Gravity.CENTER_VERTICAL);
        LinearLayout labels=add(info,stack(false),0,-2,1,0),name=put(labels,stack(true),0);
        add(name,art(tablet()?"icons/tablet.png":"icons/phone.png"),19,21,0,0);
        add(name,emphasis(text(tablet()?"本机 · Android 平板":"本机 · Android 手机",16,WHITE)),0,-2,1,10);
        String endpoint=address+":"+config.optInt("Port",9000);
        LinearLayout line=put(labels,stack(true),10);
        add(line,art("icons/globe.png"),19,19,0,0);
        TextView ipLabel=add(line,one(endpoint,16,WHITE),0,-2,1,10);
        if(ips.size()>1)ipLabel.setCompoundDrawables(null,null,glyph("chevron-down-white-180",16),null);
        copyAddress(info,endpoint);
        tap(labels,()->{
            LinearLayout panel=sheet("切换本机地址");
            for(String ip:ips)put(panel,link(ip,()->{address=ip;closeDialog();render();}),10);
            if(ips.isEmpty())put(panel,text("暂无可用的局域网地址",15,MUTED),16);
        });
        put(body,text("连接设置",17,WHITE),18);
        LinearLayout form=put(body,card(),10);
        put(form,text("监听端口",16,WHITE),0);put(form,port,10);
        put(form,text("本机密码（选填）",16,WHITE),12);passwordRow(form,password);
        if(state.optBoolean("password"))put(form,clearPass,6);
        put(form,text("密码更改仅对新连接生效。",13,MUTED),10);
        put(body,text("文件接收",17,WHITE),18);
        LinearLayout receive=put(body,card(),10);
        option(receive,"保存位置",new File(folder).getName(),()->choose(SAVE,""));
        if(!folder.equals(downloads())){
            put(receive,text(folder,13,MUTED),0);
            put(receive,link("恢复默认下载目录",()->{folder=downloads();render();}),0);
        }
        add(receive,new View(this),-1,1,0,4).setBackgroundColor(BORDER);
        option(receive,"管理访问权限","",this::permissions);
        put(receive,text("纯图片任务自动保存到系统相册，其他文件按原样保存到接收目录。更改目录仅影响新任务。",13,MUTED),8);
    }
    void option(LinearLayout container,String name,String detail,Runnable action){
        LinearLayout r=put(container,stack(true),0);r.setMinimumHeight(dp(58));
        add(r,text(name,16,WHITE),-2,-2,0,0);
        add(r,one(detail,13,MUTED),0,-2,1,10).setGravity(Gravity.END|Gravity.CENTER_VERTICAL);
        add(r,art("icons/chevron-right-secondary-180.png"),18,18,0,6);
        tap(r,action);
    }
    void permissions(){
        LinearLayout v=sheet("管理访问权限");
        option(v,"所有文件访问",allowed()?"可用":"去授权",this::storageSettings);
        option(v,"相机",cameraGranted()?"已授权":"去授权",()->{
            if(cameraGranted())startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,Uri.parse("package:"+getPackageName())));
            else camera(false);
        });
        put(v,text("相机只用于扫一扫，不影响其他功能。",14,MUTED),12);
        put(v,button("关闭",false,this::closeDialog),20);
    }
    void sources(String id){
        LinearLayout v=sheet("选择来源");
        put(v,button("从相册选择",true,()->choose(PHOTOS,id)),18);
        put(v,button("从文件选择",false,()->choose(FILES,id)),12);
        put(v,link("取消",this::closeDialog),6);
    }
    void choose(int mode,String id){
        closeDialog();pickerTarget=id;
        boolean tree=mode==TREE||mode==SAVE;
        Intent i=new Intent(tree?Intent.ACTION_OPEN_DOCUMENT_TREE:Intent.ACTION_OPEN_DOCUMENT);
        if(!tree){i.addCategory(Intent.CATEGORY_OPENABLE);i.setType(mode==PHOTOS?"image/*":"*/*");i.putExtra(Intent.EXTRA_ALLOW_MULTIPLE,true);}
        try{startActivityForResult(i,mode);}catch(Exception e){message("系统文件选择器不可用");}
    }
    protected void onActivityResult(int req,int result,Intent data){
        super.onActivityResult(req,result,data);
        if(result!=RESULT_OK||data==null)return;
        if(req==SAVE||req==TREE){
            try{
                String path=Media.folder(data.getData());
                if(req==SAVE){folder=path;render();}else submit(pickerTarget,new JSONArray().put(path),null);
            }catch(Exception e){message("请选择本机共享存储中的可读文件夹");}
        }else{
            List<Uri> uris=collect(data.getClipData());
            if(uris.isEmpty()&&data.getData()!=null)uris.add(data.getData());
            stage(uris,pickerTarget,null);
        }
    }
    List<Uri> collect(ClipData clip){
        List<Uri> list=new ArrayList<>();
        if(clip!=null)for(int i=0;i<clip.getItemCount();i++){
            Uri u=clip.getItemAt(i).getUri();if(u!=null&&"content".equals(u.getScheme()))list.add(u);
        }
        return list;
    }
    String dragID;TextView mask;
    boolean drop(DragEvent e){
        switch(e.getAction()){
            case DragEvent.ACTION_DRAG_STARTED:
                if(!screen.equals("home")||target()==null||!target().optBoolean("Online")||!state.optBoolean("ready"))return false;
                dragID=state.optString("selected");mask=text("松手即可发送",22,AQUA);mask.setGravity(Gravity.CENTER);mask.setBackgroundColor(0xe8071225);root.addView(mask,-1,-1);return true;
            case DragEvent.ACTION_DROP:
                if(valid(dragID))stage(collect(e.getClipData()),dragID,requestDragAndDropPermissions(e));break;
            case DragEvent.ACTION_DRAG_ENDED:if(mask!=null)root.removeView(mask);mask=null;break;
        }return true;
    }
    boolean valid(String id){return id!=null&&id.equals(state.optString("selected"))&&target()!=null&&target().optBoolean("Online");}
    void stage(List<Uri> uris,String id,DragAndDropPermissions grants){
        if(uris.isEmpty()||!valid(id)){if(grants!=null)grants.release();message("文件不可用或设备已变化");return;}
        File dir=new File(support,"Outbox/"+UUID.randomUUID());
        message("正在读取文件…");
        new Thread(()->{
            try{JSONArray paths=Media.stage(this,uris,dir);main.post(()->submit(id,paths,dir));}
            catch(Exception e){Media.clearTemp(dir);main.post(()->message("读取文件失败，请检查访问权限和空间"));}
            finally{if(grants!=null)grants.release();}
        }).start();
    }
    void submit(String id,JSONArray paths,File dir){
        if(!valid(id)){if(dir!=null)Media.clearTemp(dir);message("发送目标已变化或离线");return;}
        core.ask("send",(v,e)->{if(!e.isEmpty()){if(dir!=null)Media.clearTemp(dir);message(e);}refresh();},"id",id,"paths",paths);
    }
}
