package awselasticloadbalancingproxy

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnCertificateAssociationMixinProps",
		reflect.TypeOf((*CfnCertificateAssociationMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnCertificateAssociationPropsMixin",
		reflect.TypeOf((*CfnCertificateAssociationPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCertificateAssociationPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyMixinProps",
		reflect.TypeOf((*CfnProxyMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin",
		reflect.TypeOf((*CfnProxyPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnProxyPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin.AttributeProperty",
		reflect.TypeOf((*CfnProxyPropsMixin_AttributeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin.ConfigurationArchiveProperty",
		reflect.TypeOf((*CfnProxyPropsMixin_ConfigurationArchiveProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin.ConfigurationFileProperty",
		reflect.TypeOf((*CfnProxyPropsMixin_ConfigurationFileProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin.ConfigurationMetadataProperty",
		reflect.TypeOf((*CfnProxyPropsMixin_ConfigurationMetadataProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin.IpAddressingConfigurationProperty",
		reflect.TypeOf((*CfnProxyPropsMixin_IpAddressingConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_elasticloadbalancingproxy.CfnProxyPropsMixin.SubnetAndZoneProperty",
		reflect.TypeOf((*CfnProxyPropsMixin_SubnetAndZoneProperty)(nil)).Elem(),
	)
}
