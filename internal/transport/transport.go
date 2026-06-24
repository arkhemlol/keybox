// Package transport provides a transport abstraction over net.Conn and
// net.Listener for keybox IPC. The default backend uses Unix domain sockets;
// future backends (e.g. TCP) can be added behind the same interface.
package transport
