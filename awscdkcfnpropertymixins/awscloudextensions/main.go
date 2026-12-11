package awscloudextensions

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryMixinProps",
		reflect.TypeOf((*CfnProfileEntryMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin",
		reflect.TypeOf((*CfnProfileEntryPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnProfileEntryPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.AuthenticationProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_AuthenticationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.AwsProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_AwsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.CapabilityDefinitionProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_CapabilityDefinitionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.ExecProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_ExecProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.ExtensionKeyProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_ExtensionKeyProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.FilesystemProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_FilesystemProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.HttpProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_HttpProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.InheritedAuthenticationProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_InheritedAuthenticationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.InheritedExtensionKeyProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_InheritedExtensionKeyProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.InheritedHttpProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_InheritedHttpProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.InheritedProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_InheritedProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.InterfaceDefaultsProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_InterfaceDefaultsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.InterfaceProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_InterfaceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.SecretKeyProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_SecretKeyProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileEntryPropsMixin.VersionPolicyProperty",
		reflect.TypeOf((*CfnProfileEntryPropsMixin_VersionPolicyProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfileMixinProps",
		reflect.TypeOf((*CfnProfileMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfilePropsMixin",
		reflect.TypeOf((*CfnProfilePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnProfilePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfilePropsMixin.AuthenticationProperty",
		reflect.TypeOf((*CfnProfilePropsMixin_AuthenticationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfilePropsMixin.ExtensionDefaultsProperty",
		reflect.TypeOf((*CfnProfilePropsMixin_ExtensionDefaultsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfilePropsMixin.ExtensionKeyProperty",
		reflect.TypeOf((*CfnProfilePropsMixin_ExtensionKeyProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfilePropsMixin.HttpProperty",
		reflect.TypeOf((*CfnProfilePropsMixin_HttpProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfilePropsMixin.InterfaceDefaultsProperty",
		reflect.TypeOf((*CfnProfilePropsMixin_InterfaceDefaultsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_cloudextensions.CfnProfilePropsMixin.SecretKeyProperty",
		reflect.TypeOf((*CfnProfilePropsMixin_SecretKeyProperty)(nil)).Elem(),
	)
}
