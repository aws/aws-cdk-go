package awssagemaker


// The meta data of the Glue table which serves as data catalog for the `OfflineStore` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const dataCatalogConfigProperty: sagemaker.CfnFeatureGroupPropsMixin.DataCatalogConfigProperty = {
//     catalog: 'catalog',
//     database: 'database',
//     tableName: 'tableName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-featuregroup-datacatalogconfig.html
//
type CfnFeatureGroupPropsMixin_DataCatalogConfigProperty struct {
	// The name of the Glue table catalog.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-featuregroup-datacatalogconfig.html#cfn-sagemaker-featuregroup-datacatalogconfig-catalog
	//
	Catalog *string `field:"optional" json:"catalog" yaml:"catalog"`
	// The name of the Glue table database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-featuregroup-datacatalogconfig.html#cfn-sagemaker-featuregroup-datacatalogconfig-database
	//
	Database *string `field:"optional" json:"database" yaml:"database"`
	// The name of the Glue table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-featuregroup-datacatalogconfig.html#cfn-sagemaker-featuregroup-datacatalogconfig-tablename
	//
	TableName *string `field:"optional" json:"tableName" yaml:"tableName"`
}

