package awss3tables

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnNamespaceMixinProps",
		reflect.TypeOf((*CfnNamespaceMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnNamespacePropsMixin",
		reflect.TypeOf((*CfnNamespacePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnNamespacePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensMixinProps",
		reflect.TypeOf((*CfnStorageLensMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin",
		reflect.TypeOf((*CfnStorageLensPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnStorageLensPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin.AwsOrgProperty",
		reflect.TypeOf((*CfnStorageLensPropsMixin_AwsOrgProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin.CloudWatchMetricsProperty",
		reflect.TypeOf((*CfnStorageLensPropsMixin_CloudWatchMetricsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin.DataExportProperty",
		reflect.TypeOf((*CfnStorageLensPropsMixin_DataExportProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin.EncryptionConfigurationProperty",
		reflect.TypeOf((*CfnStorageLensPropsMixin_EncryptionConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin.S3BucketDestinationProperty",
		reflect.TypeOf((*CfnStorageLensPropsMixin_S3BucketDestinationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin.StorageLensScopeProperty",
		reflect.TypeOf((*CfnStorageLensPropsMixin_StorageLensScopeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin.StorageLensTableDestinationProperty",
		reflect.TypeOf((*CfnStorageLensPropsMixin_StorageLensTableDestinationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketMixinProps",
		reflect.TypeOf((*CfnTableBucketMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPolicyMixinProps",
		reflect.TypeOf((*CfnTableBucketPolicyMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPolicyPropsMixin",
		reflect.TypeOf((*CfnTableBucketPolicyPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnTableBucketPolicyPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin",
		reflect.TypeOf((*CfnTableBucketPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnTableBucketPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.EncryptionConfigurationProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_EncryptionConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.LoggingConfigurationProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_LoggingConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.MetricsConfigurationProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_MetricsConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.PartitionedPrefixProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_PartitionedPrefixProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.ReplicationConfigurationProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_ReplicationConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.ReplicationDestinationProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_ReplicationDestinationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.ReplicationMetricsProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_ReplicationMetricsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.ReplicationRuleProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_ReplicationRuleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.StorageClassConfigurationProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_StorageClassConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.TargetObjectKeyFormatProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_TargetObjectKeyFormatProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableBucketPropsMixin.UnreferencedFileRemovalProperty",
		reflect.TypeOf((*CfnTableBucketPropsMixin_UnreferencedFileRemovalProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTableMixinProps",
		reflect.TypeOf((*CfnTableMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePolicyMixinProps",
		reflect.TypeOf((*CfnTablePolicyMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePolicyPropsMixin",
		reflect.TypeOf((*CfnTablePolicyPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnTablePolicyPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin",
		reflect.TypeOf((*CfnTablePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnTablePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.CompactionProperty",
		reflect.TypeOf((*CfnTablePropsMixin_CompactionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.IcebergMetadataProperty",
		reflect.TypeOf((*CfnTablePropsMixin_IcebergMetadataProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.IcebergPartitionFieldProperty",
		reflect.TypeOf((*CfnTablePropsMixin_IcebergPartitionFieldProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.IcebergPartitionSpecProperty",
		reflect.TypeOf((*CfnTablePropsMixin_IcebergPartitionSpecProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.IcebergSchemaProperty",
		reflect.TypeOf((*CfnTablePropsMixin_IcebergSchemaProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.IcebergSchemaV2Property",
		reflect.TypeOf((*CfnTablePropsMixin_IcebergSchemaV2Property)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.IcebergSortFieldProperty",
		reflect.TypeOf((*CfnTablePropsMixin_IcebergSortFieldProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.IcebergSortOrderProperty",
		reflect.TypeOf((*CfnTablePropsMixin_IcebergSortOrderProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.SchemaFieldProperty",
		reflect.TypeOf((*CfnTablePropsMixin_SchemaFieldProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.SchemaV2FieldProperty",
		reflect.TypeOf((*CfnTablePropsMixin_SchemaV2FieldProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.SnapshotManagementProperty",
		reflect.TypeOf((*CfnTablePropsMixin_SnapshotManagementProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnTablePropsMixin.StorageClassConfigurationProperty",
		reflect.TypeOf((*CfnTablePropsMixin_StorageClassConfigurationProperty)(nil)).Elem(),
	)
}
