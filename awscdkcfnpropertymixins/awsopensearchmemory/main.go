package awsopensearchmemory

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_opensearchmemory.CfnSpaceMixinProps",
		reflect.TypeOf((*CfnSpaceMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_opensearchmemory.CfnSpacePropsMixin",
		reflect.TypeOf((*CfnSpacePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnSpacePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_opensearchmemory.CfnSpacePropsMixin.EncryptionConfigurationProperty",
		reflect.TypeOf((*CfnSpacePropsMixin_EncryptionConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_opensearchmemory.CfnSpacePropsMixin.MemoryStrategyConfigurationProperty",
		reflect.TypeOf((*CfnSpacePropsMixin_MemoryStrategyConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_opensearchmemory.CfnSpacePropsMixin.MemoryStrategyProperty",
		reflect.TypeOf((*CfnSpacePropsMixin_MemoryStrategyProperty)(nil)).Elem(),
	)
}
