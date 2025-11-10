
¯
internal/service/pb/base.protobase"3
SortReq
order (	Rorder
sort (	Rsort":
PageReq
	page_size (RpageSize
page (Rpage"2

ResultResp
code (Rcode
msg (	Rmsg" 
PageResp
total (RtotalB8Z6github.com/plumriver/zeroproject/internal/service/basebproto3
à	
internal/service/pb/book.protobookinternal/service/pb/base.proto"X
Book
id (Rid
name (	Rname
auth (	Rauth
content (	Rcontent"6
BookQueryReq
name (	Rname
auth (	Rauth"Q
BookCreateReq
name (	Rname
auth (	Rauth
content (	Rcontent"a
BookUpdateReq
id (Rid
name (	Rname
auth (	Rauth
content (	Rcontent"
	BookIdReq
id (Rid"Z
BookListReq!
sort (2.base.SortReqRsort(
query (2.book.BookQueryReqRquery"}
BookPageReq!
page (2.base.PageReqRpage!
sort (2.base.SortReqRsort(
query (2.book.BookQueryReqRquery"J
BookResp
r (2.base.ResultRespRr
data (2
.book.BookRdata"N
BookListResp
r (2.base.ResultRespRr
data (2
.book.BookRdata"r
BookPageResp
r (2.base.ResultRespRr"
page (2.base.PageRespRpage
data (2
.book.BookRdata2¶
BookService1

CreateBook.book.BookCreateReq.book.BookResp*
GetBook.book.BookIdReq.book.BookResp1

UpdateBook.book.BookUpdateReq.book.BookResp-

DeleteBook.book.BookIdReq.book.BookResp2
	ListBooks.book.BookListReq.book.BookListResp2
	PageBooks.book.BookPageReq.book.BookPageRespBZ/bookbproto3