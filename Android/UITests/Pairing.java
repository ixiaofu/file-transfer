package com.lywildcard.filetransfer;

import android.app.*;
import android.content.*;
import android.os.*;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.widget.EditText;
import android.widget.ScrollView;
import java.util.List;
import android.graphics.*;
import com.google.zxing.*;
import com.google.zxing.common.BitMatrix;
import com.google.zxing.qrcode.QRCodeWriter;
import java.io.*;
import java.util.function.BooleanSupplier;
import org.json.*;

/** Separate instrumentation APK. Install on an isolated emulator only. */
public class Pairing extends Instrumentation {
    Bundle args;MainActivity app;
    public void onCreate(Bundle b){args=b;start();}
    void until(BooleanSupplier condition,String label)throws Exception{
        for(int i=0;i<160;i++){
            boolean[] flag={false};runOnMainSync(()->flag[0]=condition.getAsBoolean());
            if(flag[0])return;
            Thread.sleep(250);
        }
        throw new Exception(label+" "+app.lastError+" "+app.state.optString("problem"));
    }
    void shot(String name)throws Exception{
        Thread.sleep(700);shotNow(name);
    }
    void shotNow(String name)throws Exception{
        Bitmap b=getUiAutomation().takeScreenshot();
        try(OutputStream out=new FileOutputStream(new File(app.getExternalFilesDir(null),name+".png"))){
            b.compress(Bitmap.CompressFormat.PNG,100,out);
        }
    }
    String decode(String s)throws Exception{
        BitMatrix matrix=new QRCodeWriter().encode(s,BarcodeFormat.QR_CODE,512,512);
        byte[] image=new byte[512*512];
        for(int y=0;y<512;y++)for(int x=0;x<512;x++)image[512*y+x]=matrix.get(x,y)?0:(byte)255;
        return ScannerView.decode(image,512,512);
    }
    // Exercise live layout with synthetic values in the test process only.
    void layouts()throws Exception{
        runOnMainSync(()->app.main.removeCallbacks(app.loop));
        until(()->!app.fetching,"pending snapshot");
        JSONObject original=app.state;
        JSONObject sample=new JSONObject(original.toString());
        JSONObject peer=new JSONObject().put("ID","sample-id").put("Name","MacBook Pro")
            .put("Online",true).put("Image","device/macbook.png");
        sample.put("selected","sample-id").put("devices",new JSONArray().put(peer));
        JSONArray tasks=new JSONArray();
        for(int k=0;k<2;k++){
            JSONObject file=new JSONObject().put("Image",k==0?"folder/code.png":"file/design.png");
            tasks.put(new JSONObject().put("ID","task"+k).put("State","传输中")
                .put("Title",k==0?"项目源码":"设计稿.psd").put("Sent",k==0)
                .put("Peer","sample-id").put("Name","MacBook Pro").put("Total",100000000)
                .put("Bytes",k==0?68000000:42000000).put("Rate",k==0?90701824:34393292)
                .put("Items",new JSONArray().put(file)));
        }
        sample.put("tasks",tasks).put("slots",2);
        try{
            runOnMainSync(()->{
                app.state=sample;app.go("home");
                if(app.submitText.isEnabled())throw new AssertionError("empty text");
                app.editor.setText("Project\nReview");
                if(!app.submitText.isEnabled())throw new AssertionError("send disabled");
                app.editor.setText("");
            });
            shot("active");shot("active2");
            sample.put("tasks",new JSONArray()).put("devices",new JSONArray()).put("selected","").put("slots",0);
            runOnMainSync(()->app.render());shot("empty");
            runOnMainSync(()->app.go("settings"));shot("preferences");
        }finally{
            runOnMainSync(()->{app.state=original;app.go("home");app.main.post(app.loop);});
        }
    }
    // Each screenshot uses the production views. Only task data are artificial.
    void motion()throws Exception{
        runOnMainSync(()->app.main.removeCallbacks(app.loop));
        until(()->!app.fetching,"pending snapshot");
        JSONObject original=app.state, sample=new JSONObject(original.toString());
        JSONObject peer=new JSONObject().put("ID","sample-id").put("Name","MacBook Pro")
            .put("Online",true).put("Image","device/macbook.png");
        sample.put("selected","sample-id").put("devices",new JSONArray().put(peer));
        JSONArray tasks=new JSONArray();
        for(int k=0;k<2;k++){
            JSONObject file=new JSONObject().put("Image","file/design.png").put("Path","设计稿.psd")
                .put("Size",50331648).put("Offset",25165824);
            tasks.put(new JSONObject().put("ID","task"+k).put("State","传输中")
                .put("Title","设计稿.psd").put("Sent",k==0).put("Created",System.currentTimeMillis())
                .put("Peer","sample-id").put("Name","MacBook Pro").put("Total",50331648)
                .put("Bytes",25165824).put("Rate",(k==0?62:38)*1048576)
                .put("Items",new JSONArray().put(file)));
        }
        sample.put("tasks",tasks).put("slots",2);
        try{
            runOnMainSync(()->{app.state=sample;app.go("home");});
            shot("motion-home");shot("motion-home2");
            android.view.ViewGroup hero=(android.view.ViewGroup)app.body.getChildAt(1);
            TransferMotion stream=(TransferMotion)hero.getChildAt(0);
            for(int i:new int[]{0,100,250,500,750,1000,1250,1500,-1,-2}){
                Bitmap b=Bitmap.createBitmap(stream.getWidth(),stream.getHeight(),Bitmap.Config.ARGB_8888);
                runOnMainSync(()->stream.drawFrame(new Canvas(b),i<0?500:i,i<0));
                String name=i<0?"reduced"+i:"frame-"+i;
                try(OutputStream out=new FileOutputStream(new File(app.getExternalFilesDir(null),name+".png"))){
                    b.compress(Bitmap.CompressFormat.PNG,100,out);
                }
                b.recycle();
            }
            runOnMainSync(()->{app.detail="task1";app.go("detail");});
            shot("motion-detail");
            sample.put("tasks",new JSONArray().put(tasks.get(0))).put("slots",1);
            runOnMainSync(()->app.go("home"));shot("sending");
            sample.put("tasks",new JSONArray().put(tasks.get(1)));
            runOnMainSync(()->app.render());shot("receiving");
            sample.put("selected","").put("devices",new JSONArray()).put("tasks",new JSONArray().put(tasks.get(1)));
            runOnMainSync(()->app.go("home"));shot("incoming");
            JSONObject j=tasks.getJSONObject(1);
            j.put("State","已暂停");
            runOnMainSync(()->app.render());shot("paused");
            sample.put("selected","sample-id").put("devices",new JSONArray().put(peer));
            j.put("State","传输完成").put("Finished",System.currentTimeMillis()).put("Bytes",50331648);
            sample.put("slots",0);
            runOnMainSync(()->app.render());Thread.sleep(155);
            shotNow("motion-done");shot("motion-end");
        }finally{
            runOnMainSync(()->{app.state=original;app.go("home");app.main.post(app.loop);});
        }
    }
    static void checkInputs(View view,boolean expectIdle){
        if((view instanceof ScrollView||view instanceof EditText)&&view.isVerticalScrollBarEnabled())
            throw new AssertionError("Visible scroll bar on "+view.getClass());
        if(expectIdle&&view instanceof EditText&&view.isFocused())throw new AssertionError("Unexpected input focus");
        if(view instanceof ViewGroup){
            ViewGroup group=(ViewGroup)view;
            for(int i=0;i<group.getChildCount();i++)checkInputs(group.getChildAt(i),expectIdle);
        }
    }
    void clickAt(View target)throws Exception{
        Thread.sleep(500);
        int[] point=new int[2];
        runOnMainSync(()->{
            target.getLocationOnScreen(point);
            point[0]+=target.getWidth()/2;point[1]+=target.getHeight()/2;
        });
        long now=SystemClock.uptimeMillis();
        for(int action:new int[]{MotionEvent.ACTION_DOWN,MotionEvent.ACTION_UP}){
            MotionEvent e=MotionEvent.obtain(now,SystemClock.uptimeMillis(),action,point[0],point[1],0);
            sendPointerSync(e);e.recycle();
        }
        Thread.sleep(500);
    }
    int[] deviceBounds(){
        ViewGroup hero=(ViewGroup)app.body.getChildAt(1);
        ViewGroup line=(ViewGroup)hero.getChildAt(1);
        View left=line.getChildAt(0),right=line.getChildAt(2);
        return new int[]{left.getLeft(),left.getTop(),left.getWidth(),right.getLeft(),right.getTop(),right.getWidth()};
    }
    void busyQueue()throws Exception{
        runOnMainSync(()->app.main.removeCallbacks(app.loop));
        until(()->!app.fetching,"pending snapshot");
        JSONObject idle=new JSONObject(app.state.toString());
        String name="MacBook Pro — 产品设计工作室的超长设备名称 1234567890";
        JSONObject peer=new JSONObject().put("ID","qa").put("Online",true).put("Name",name).put("Image","device/macbook.png");
        idle.put("selected","qa").put("devices",new JSONArray().put(peer)).put("tasks",new JSONArray()).put("slots",0);
        runOnMainSync(()->{app.state=idle;app.go("home");app.editor.setText("Keep draft");});
        shot("idle");
        int[] before=deviceBounds();
        int width=app.submitText.getWidth();
        int[] pos=new int[2];app.submitText.getLocationOnScreen(pos);
        android.util.Log.i("QueueQA","Send bounds "+pos[0]+","+pos[1]+","+width+","+app.submitText.getHeight());
        // Exercise the real click listener, but keep the test device offline.
        runOnMainSync(()->{app.work=true;app.submitText.performClick();app.work=false;});
        Thread.sleep(70);
        if(app.submitText.getScaleX()!=1f||width!=app.dp(96)||app.submitText.getWidth()!=width)throw new AssertionError("Send resized");
        runOnMainSync(()->app.setSendingText(true));
        shot("pending");
        if(app.submitText.getWidth()!=width||app.submitText.isEnabled())throw new AssertionError("Sending state");
        runOnMainSync(()->app.setSendingText(false));
        JSONObject busy=new JSONObject(idle.toString()).put("slots",10);
        for(int i=0;i<300;i++){
            JSONObject item=Core.obj("Image","file/generic.png","Path","test.pdf","Size",1000000000,"Offset",0);
            busy.getJSONArray("tasks").put(Core.obj("ID","test-"+i,"Name",name,"Title","压力测试 "+i,"Peer","qa","Sent",i%2==1,
                "State",i<10?"传输中":"传输完成","Created",1730000000000L-i,"Items",new JSONArray().put(item),"Total",1000000000,"Bytes",0,"Rate",0));
        }
        runOnMainSync(()->{app.state=busy;app.render();});
        shot("busy");
        if(!java.util.Arrays.equals(before,deviceBounds()))throw new AssertionError("Device moved");
        for(String page:new String[]{"home","detail","history"}){
            if(!page.equals("home"))runOnMainSync(()->{app.detail="test-0";app.go(page);});
            Thread.sleep(450);
            View list=app.scroll;
            runOnMainSync(()->app.scroll.smoothScrollTo(0,app.dp(600)));
            for(int tick=1;tick<=12;tick++){
                JSONObject next=new JSONObject(app.state.toString());
                for(int i=0;i<10;i++){
                    JSONObject task=next.getJSONArray("tasks").getJSONObject(i);
                    task.put("Rate",3456000+tick*1000).put("Bytes",tick*1000000);
                    task.getJSONArray("Items").getJSONObject(0).put("Offset",tick*1000000);
                }
                MainActivity.Changes diff=new MainActivity.Changes(app.state,next,page.equals("detail")?"test-0":"");
                runOnMainSync(()->app.updateScreen(next,diff));
                if(list!=app.scroll)throw new AssertionError("Rebuilt "+page);
                Thread.sleep(80);
            }
            if(!page.equals("detail")&&list.getScrollY()<=0)throw new AssertionError("Lost scroll position");
            if(page.equals("home")&&(!app.editor.getText().toString().equals("Keep draft")||app.submitText.getWidth()!=width))
                throw new AssertionError("Changed input");
            shot("progress-"+page);
        }
        runOnMainSync(()->app.go("settings"));shot("centered");
        ViewGroup info=(ViewGroup)app.body.getChildAt(0);
        for(int i=0;i<2;i++){
            View child=info.getChildAt(i);
            if(Math.abs(child.getTop()-(info.getHeight()-child.getBottom()))>1)throw new AssertionError("Settings card alignment");
        }
    }
    void testInputFocus()throws Exception{
        runOnMainSync(()->app.main.removeCallbacks(app.loop));
        until(()->!app.fetching&&app.editor!=null&&app.editor.isShown(),"home");
        runOnMainSync(()->checkInputs(app.root,true));
        clickAt(app.editor);
        until(()->app.editor.hasFocus(),"Cannot focus editor");
        runOnMainSync(()->{app.editor.setText("Keep\nDraft");app.editor.setSelection(2);app.render();});
        runOnMainSync(()->{if(!app.editor.hasFocus()||app.editor.getSelectionStart()!=2)throw new AssertionError("Lost editing on refresh");});
        clickAt(app.bar.getChildAt(1));
        until(()->!app.editor.hasFocus(),"Outside tap");
        clickAt(app.editor);
        until(()->app.editor.hasFocus(),"Retap editor");
        runOnMainSync(()->{app.go("devices");checkInputs(app.root,true);});
        clickAt(app.filterField);
        until(()->app.filterField.hasFocus(),"Cannot focus search");
        runOnMainSync(()->{app.manual(null);checkInputs(app.root,true);});
        Thread.sleep(500);
        View panel=app.modal.findViewById(android.R.id.content);
        List<EditText> inputs=new java.util.ArrayList<>();
        runOnMainSync(()->{
            checkInputs(panel,true);
            for(View view:panel.getFocusables(View.FOCUS_FORWARD))if(view instanceof EditText)inputs.add((EditText)view);
            if(inputs.size()<2)throw new AssertionError("IP and port fields missing");
        });
        clickAt(inputs.get(0));
        until(()->inputs.get(0).hasFocus(),"IP field");
        clickAt(inputs.get(1));
        until(()->inputs.get(1).hasFocus()&&!inputs.get(0).hasFocus(),"Switch input fields");
        ViewGroup form=(ViewGroup)inputs.get(0).getParent();
        clickAt(form.getChildAt(form.indexOfChild(inputs.get(0))-1));
        until(()->!inputs.get(1).hasFocus(),"Sheet outside tap");
        runOnMainSync(()->{
            app.closeDialog();checkInputs(app.root,true);
            app.go("history");checkInputs(app.root,true);
            app.go("settings");checkInputs(app.root,true);
            app.go("home");checkInputs(app.root,true);
            if(!app.editor.getText().toString().equals("Keep\nDraft"))throw new AssertionError("Draft lost");
            app.inbox=true;app.render();checkInputs(app.root,true);
        });
    }
    public void onStart(){
        Bundle result=new Bundle();
        try{
            Intent i=new Intent(getTargetContext(),MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            app=(MainActivity)startActivitySync(i);
            until(()->app.state.optBoolean("ready"),"not ready");
            shot("home");
            if(args.getString("busy")!=null){
                busyQueue();result.putString("stream","PASS busy list, fixed button and devices, centered settings\n");
                finish(Activity.RESULT_OK,result);return;
            }
            if(args.getString("focus")!=null){
                testInputFocus();result.putString("stream","PASS scroll indicators, input focus, navigation, dialogs and draft\n");
                finish(Activity.RESULT_OK,result);return;
            }
            if(args.getString("motion")!=null){
                motion();result.putString("stream","PASS motion screenshots\n");
                finish(Activity.RESULT_OK,result);return;
            }
            if(args.getString("layout")!=null){
                layouts();
                result.putString("stream","PASS home, empty queue, text state and live rates layout\n");
                finish(Activity.RESULT_OK,result);return;
            }
            runOnMainSync(()->app.go("devices"));shot("devices");
            runOnMainSync(()->app.manual(null));shot("add");
            runOnMainSync(()->app.closeDialog());
            runOnMainSync(()->app.localCode());Thread.sleep(600);shot("local-code");
            runOnMainSync(()->app.closeDialog());
            runOnMainSync(()->app.go("settings"));shot("settings");
            runOnMainSync(()->app.go("devices"));
            if(!app.cameraGranted())throw new Exception("Use a test emulator with virtual camera enabled");
            runOnMainSync(()->app.startCamera());shot("camera");
            String invalid=decode("https://example.org");
            String before=app.state.optString("selected");
            int count=app.list("devices").size();
            runOnMainSync(()->app.scanResult(invalid));
            Thread.sleep(850);
            if(count!=app.list("devices").size()||!before.equals(app.state.optString("selected")))throw new Exception("invalid device");
            shot("invalid");
            int prior=app.list("tasks").size();
            String payload=decode("FileTransfer:1:10.0.2.2:"+args.getString("port")+":Zml4dHVyZQ");
            runOnMainSync(()->{app.closeDialog();app.startCamera();});Thread.sleep(900);runOnMainSync(()->app.scanResult(payload));
            until(()->app.target()!=null&&app.target().optBoolean("Online")&&app.screen.equals("home"),"not selected");
            shot("online");
            File f=new File(app.getCacheDir(),"移动端样本.txt");
            try(OutputStream os=new FileOutputStream(f)){os.write((app.tablet()?"Android Tablet 共享工程":"Android Phone 共享工程").getBytes("UTF-8"));}
            runOnMainSync(()->{
                String id=app.state.optString("selected");
                app.action("text",null,"id",id,"text","Android 发送回执\n第二行");
                app.submit(id,new JSONArray().put(f.getAbsolutePath()),null);
            });
            until(()->{
                int success=0;
                for(JSONObject task:app.list("tasks"))if("传输完成".equals(task.optString("State")))success++;
                return success>=prior+3&&"桌面端发来消息".equals(app.state.optString("text"));
            },"transfer");
            shot("received");
            runOnMainSync(()->app.go("history"));shot("history");
            runOnMainSync(()->app.filterField.setText("no-result-xyz"));
            until(()->app.body.getChildCount()==2,"no match search");
            runOnMainSync(()->app.filterField.setText(""));
            until(()->app.body.getChildCount()>2,"search reset");
            runOnMainSync(()->{
                app.detail=app.list("tasks").get(0).optString("ID");
                app.go("detail");app.refresh();
            });shot("detail");
            result.putString("stream","PASS QR-only decoding, peer selected, bidirectional file and text, Photos and mixed task\n");
            finish(Activity.RESULT_OK,result);
        }catch(Throwable t){
            result.putString("stream","FAIL "+android.util.Log.getStackTraceString(t)+"\n");
            finish(Activity.RESULT_CANCELED,result);
        }
    }
}
