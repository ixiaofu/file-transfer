package com.lywildcard.filetransfer;

import android.content.*;
import android.graphics.*;
import android.database.Cursor;
import android.net.Uri;
import android.os.*;
import android.provider.*;
import java.io.*;
import java.util.*;
import org.json.*;

final class Media {
    // Keep per-item receipts across a retry. Only publish valid images through MediaStore.
    static boolean save(Context context,String id,JSONArray paths){
        SharedPreferences prefs=context.getSharedPreferences("albums",0);
        ContentResolver resolver=context.getContentResolver();
        if(paths==null||paths.length()==0)return false;
        for(int i=0;i<paths.length();i++){
            String key=id+"."+i;
            String previous=prefs.getString(key,null);
            if(previous!=null){
                try(InputStream old=resolver.openInputStream(Uri.parse(previous))){if(old!=null)continue;}
                catch(Exception ignored){}
            }
            File source=new File(paths.optString(i));
            BitmapFactory.Options info=new BitmapFactory.Options();info.inJustDecodeBounds=true;
            BitmapFactory.decodeFile(source.getPath(),info);
            if(info.outWidth<=0||info.outMimeType==null)return false;
            Uri item=null;
            try{
                ContentValues row=new ContentValues();
                String name=source.getName();
                row.put(MediaStore.Images.Media.DISPLAY_NAME,name.startsWith(".")?"photo"+name:name);
                row.put(MediaStore.Images.Media.MIME_TYPE,info.outMimeType);
                row.put(MediaStore.Images.Media.RELATIVE_PATH,"Pictures/FileTransfer");
                row.put(MediaStore.Images.Media.IS_PENDING,1);
                item=resolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI,row);
                if(item==null)return false;
                try(InputStream input=new FileInputStream(source);OutputStream output=resolver.openOutputStream(item)){
                    copy(input,output);
                }
                row.clear();row.put(MediaStore.Images.Media.IS_PENDING,0);
                if(resolver.update(item,row,null,null)!=1||!prefs.edit().putString(key,item.toString()).commit())throw new IOException();
            }catch(Exception e){if(item!=null)try{resolver.delete(item,null,null);}catch(Exception ignored){}return false;}
        }
        return true;
    }
    static void copy(InputStream input,OutputStream output)throws IOException{
        byte[] data=new byte[131072];int n;
        while((n=input.read(data))!=-1)output.write(data,0,n);
    }
    static void clearTemp(File f){
        File[] files=f.listFiles();if(files!=null)for(File child:files)clearTemp(child);
        f.delete();
    }
    static JSONArray stage(Context c,List<Uri> uris,File dest)throws Exception{
        if(!dest.mkdirs())throw new IOException();
        JSONArray result=new JSONArray();
        for(Uri u:uris){
            String name=null;
            try(Cursor cr=c.getContentResolver().query(u,new String[]{OpenableColumns.DISPLAY_NAME},null,null,null)){
                if(cr!=null&&cr.moveToFirst())name=cr.getString(0);
            }
            if(name==null||name.isEmpty())name="文件";
            if(name.contains("/")||name.contains("\\")||name.equals(".")||name.equals(".."))throw new IOException();
            File f=new File(dest,name);
            int n=1;
            while(f.exists())f=new File(dest,"("+(++n)+") "+name);
            try(InputStream in=c.getContentResolver().openInputStream(u);OutputStream out=new FileOutputStream(f)){
                copy(in,out);
            }
            result.put(f.getAbsolutePath());
        }
        return result;
    }
    static String folder(Uri tree)throws Exception{
        if(!"com.android.externalstorage.documents".equals(tree.getAuthority()))throw new IOException();
        String[] path=DocumentsContract.getTreeDocumentId(tree).split(":",2);
        if(path.length!=2||!"primary".equals(path[0]))throw new IOException();
        File root=Environment.getExternalStorageDirectory().getCanonicalFile();
        File f=new File(root,path[1]).getCanonicalFile();
        if(!f.getPath().startsWith(root.getPath()+"/")||!f.isDirectory()||!f.canRead())throw new IOException();
        return f.getPath();
    }
}
