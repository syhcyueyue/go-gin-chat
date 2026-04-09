$(document).ready(function(){

    $(document).on('click', '#chat-list-li-top', function() {
    // $("#chat-list-li-top").click(function (){
        let offset = $("#hidden-chat-list-li-top").attr('data-offset')
        let room_id = $('.room').attr('data-room_id')
        let uid = getURLParam('uid')
        let currentUid = $("#body-room").attr("data-uid")
        $.ajax({
            url: '/pagination?room_id='+room_id+'&offset='+offset+'&uid='+uid,
            success: function(data) {
                //设置数据
                var item = data.data.list
                if ( item == null )
                {
                    layer.msg('没有更多了！')
                    $("#hidden-chat-list-li-top").attr('data-offset',offset)
                    $("#chat-list-li-top").hide()
                    return false
                }


                $.each(item,function (index, value) {
                    let isRecalled = value.is_recalled == 1;
                    let recalledClass = isRecalled ? 'recalled' : '';
                    let recallBtn = '';
                    if (value.user_id == currentUid && !isRecalled) {
                        recallBtn = '<span class="recall-btn" onclick="recallMessage(' + value.id + ', this)" title="撤回消息">↩</span>';
                    }

                    if ( value.user_id == currentUid )
                    {
                        $('#chat-list-li-top').after(
                            '<li class="right ' + recalledClass + '" data-msg-id="' + value.id + '"><img src="/static/images/user/' +
                            value.avatar_id +
                            '.png" alt=""><b>' +
                            value.username +
                            '</b><i>' +
                            value.created_at +
                            '</i>' + recallBtn + '<div class="aaa">' +
                            value.content+
                            '</div></li>');
                    }else{
                        $('#chat-list-li-top').after(
                            '<li class="left ' + recalledClass + '" data-msg-id="' + value.id + '"><img src="/static/images/user/' +
                            value.avatar_id +
                            '.png" alt=""><b>' +
                            value.username +
                            '</b><i>' +
                            value.created_at +
                            '</i><div class="aaa">' +
                            value.content+
                            '</div></li>');
                    }

                })
                $("#hidden-chat-list-li-top").attr('data-offset',parseInt(offset)+100)

            },
            error: function(data) {

            }
        });
    })
})


var getURLParam = function(name) {
    return decodeURIComponent((new RegExp('[?|&]' + name + '=' + '([^&;]+?)(&|#|;|$)', "ig").exec(location.search) || [, ""])[1].replace(/\+/g, '%20')) || '';
};