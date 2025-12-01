package srcmap

import (
	"fmt"
	"io"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/vm"
)

func NewSourceMapTracer(srcMaps map[common.Address]*SourceMap, out io.Writer) *SourceMapTracer {
	return &SourceMapTracer{srcMaps, out}
}

type SourceMapTracer struct {
	srcMaps map[common.Address]*SourceMap
	out     io.Writer
}

func (s *SourceMapTracer) info(codeAddr common.Address, pc uint64) string {
	info := "unknown-contract"
	srcMap, ok := s.srcMaps[codeAddr]
	if ok {
		info = srcMap.FormattedInfo(pc)
	}
	return info
}

func (s *SourceMapTracer) OnOpCode(pc uint64, opcode byte, gas, cost uint64, scope tracing.OpContext, rData []byte, depth int, err error) {
	op := vm.OpCode(opcode)
	var top []string
	stk := scope.StackData()
	for i := len(stk) - 1; i >= 0; i-- {
		top = append(top, stk[i].Hex())
		if len(top) == 4 {
			break
		}
	}
	stkInfo := fmt.Sprintf("[%s]", strings.Join(top, ", "))

	if op.IsPush() {
		var val []byte
		sc, ok := scope.(*vm.ScopeContext)
		if ok {
			start := pc + 1
			end := uint64(op) - uint64(vm.PUSH1) + 1
			val = sc.Contract.Code[start : start+end]
		} else {
			val = []byte("N/A")
		}
		fmt.Fprintf(s.out, "%-40s : pc %x opcode %s (%x) \t| stk[:%d] %s\n", s.info(scope.Address(), pc), pc, op.String(), val, len(top), stkInfo)
		return
	}
	fmt.Fprintf(s.out, "%-40s : pc %x opcode %s \t\t| stk[:%d] %s\n", s.info(scope.Address(), pc), pc, op.String(), len(top), stkInfo)
}

func (s *SourceMapTracer) OnFault(pc uint64, opcode byte, gas, cost uint64, scope tracing.OpContext, depth int, err error) {
	op := vm.OpCode(opcode)
	fmt.Fprintf(s.out, "%-40s: pc %x opcode %s FAULT %v\n", s.info(scope.Address(), pc), pc, op.String(), err)
	fmt.Println("----")
	fmt.Fprintf(s.out, "calldata: %x\n", scope.CallInput())
	fmt.Println("----")
	fmt.Fprintf(s.out, "memory: %x\n", scope.MemoryData())
	fmt.Println("----")
	fmt.Fprintf(s.out, "stack:\n")
	stack := scope.StackData()
	for i := range stack {
		fmt.Fprintf(s.out, "%3d: %x\n", -i, stack[len(stack)-1-i].Bytes32())
	}
}

func (s *SourceMapTracer) Hooks() *tracing.Hooks {
	return &tracing.Hooks{
		OnOpcode: s.OnOpCode,
		OnFault:  s.OnFault,
	}
}
