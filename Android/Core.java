package com.lywildcard.filetransfer;

import android.content.*;
import android.os.*;
import java.io.*;
import java.util.concurrent.*;
import java.util.concurrent.atomic.*;
import java.util.*;
import org.json.*;

final class Core {
    interface Reply {void done(JSONObject value,String error);}
    static JSONObject obj(Object... pairs){
        JSONObject o=new JSONObject();
        try {for(int i=0;i<pairs.length;i+=2)o.put((String)pairs[i],pairs[i+1]);}
        catch(JSONException e){throw new IllegalArgumentException(e);}
        return o;
    }
    final Handler ui=new Handler(Looper.getMainLooper());
    final ExecutorService writer=Executors.newSingleThreadExecutor(),media=Executors.newSingleThreadExecutor();
    private final Map<Integer,Reply> callbacks=new ConcurrentHashMap<>();
    final AtomicInteger sequence=new AtomicInteger();
    final Context context;
    final java.lang.Process process;
    private final BufferedWriter out;
    volatile boolean closed;
    Core(Context app) throws IOException {
        context=app;
        process=new ProcessBuilder(app.getApplicationInfo().nativeLibraryDir+"/libtransfer.so")
            .directory(app.getFilesDir()).redirectError(ProcessBuilder.Redirect.INHERIT).start();
        out=new BufferedWriter(new OutputStreamWriter(process.getOutputStream(),"UTF-8"));
        new Thread(this::listen,"transfer-responses").start();
    }
    private void listen(){
        try(BufferedReader reader=new BufferedReader(new InputStreamReader(process.getInputStream(),"UTF-8"))){
            String s;
            while((s=reader.readLine())!=null){
                JSONObject response=new JSONObject(s);
                if(response.has("album")){
                    media.execute(()->{
                        String id=response.optString("album");
                        boolean ok=Media.save(context,id,response.optJSONArray("paths"));
                        write(obj("op","receipt","id",id,"ok",ok));
                    });
                    continue;
                }
                Reply cb=callbacks.remove(response.optInt("seq"));
                if(cb!=null)ui.post(()->cb.done(response.optJSONObject("value"),response.optString("error")));
            }
        }catch(Exception ignored){}finally{
            closed=true;
            for(Reply cb:callbacks.values())ui.post(()->cb.done(null,"传输服务已停止，请重新打开应用"));
            callbacks.clear();
        }
    }
    void write(JSONObject o){
        if(!writer.isShutdown())writer.execute(()->{
            try{out.write(o.toString());out.newLine();out.flush();}
            catch(IOException e){process.destroy();}
        });
    }
    void ask(String op,Reply cb,Object...pairs){
        if(closed){if(cb!=null)cb.done(null,"传输服务已停止，请重新打开应用");return;}
        int n=sequence.incrementAndGet();
        if(cb!=null)callbacks.put(n,cb);
        JSONObject q=obj(pairs);
        try {q.put("op",op).put("seq",n);}catch(JSONException impossible){throw new AssertionError();}
        write(q);
    }
    void close(){ask("flush",(v,e)->{process.destroy();writer.shutdown();media.shutdown();});}
}
