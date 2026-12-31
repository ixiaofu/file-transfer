package com.lywildcard.filetransfer;

import android.app.*;
import android.hardware.Camera;
import android.view.*;
import com.google.zxing.*;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.qrcode.QRCodeReader;
import java.util.concurrent.*;
import java.util.function.Consumer;

/** QR-only reader. Never sends arbitrary barcode data to Intent handlers. */
@SuppressWarnings("deprecation")
final class ScannerView extends SurfaceView implements SurfaceHolder.Callback {
    private final Activity host;
    private final Consumer<String> result;
    private Camera camera;
    private final ExecutorService decoder=Executors.newSingleThreadExecutor();
    private boolean finished;
    ScannerView(Activity host,Consumer<String> result){
        super(host);this.host=host;this.result=result;getHolder().addCallback(this);
    }
    public void surfaceCreated(SurfaceHolder holder){
        try{
            camera=Camera.open();
            Camera.CameraInfo info=new Camera.CameraInfo();
            Camera.getCameraInfo(0,info);
            camera.setDisplayOrientation((info.orientation+360-host.getDisplay().getRotation()*90)%360);
            Camera.Parameters p=camera.getParameters();
            if(p.getSupportedFocusModes().contains(Camera.Parameters.FOCUS_MODE_CONTINUOUS_PICTURE))
                p.setFocusMode(Camera.Parameters.FOCUS_MODE_CONTINUOUS_PICTURE);
            camera.setParameters(p);camera.setPreviewDisplay(holder);camera.startPreview();next();
        }catch(Exception e){post(()->{if(!finished){stop();result.accept(null);}});}
    }
    void next(){
        if(finished||camera==null)return;
        camera.setOneShotPreviewCallback((bytes,c)->{
            if(finished||bytes==null)return;
            Camera.Size size=c.getParameters().getPreviewSize();
            decoder.execute(()->{
                try{
                    String code=decode(bytes,size.width,size.height);
                    post(()->{if(!finished){stop();result.accept(code);}});
                }catch(Exception ignored){postDelayed(this::next,90);}
            });
        });
    }
    static String decode(byte[] data,int w,int h)throws Exception{
        LuminanceSource src=new PlanarYUVLuminanceSource(data,w,h,0,0,w,h,false);
        return new QRCodeReader().decode(new BinaryBitmap(new HybridBinarizer(src))).getText();
    }
    public void surfaceChanged(SurfaceHolder h,int f,int w,int height){}
    public void surfaceDestroyed(SurfaceHolder h){stop();}
    void stop(){
        finished=true;
        if(camera!=null){camera.setPreviewCallback(null);camera.stopPreview();camera.release();camera=null;}
        decoder.shutdownNow();
    }
}
