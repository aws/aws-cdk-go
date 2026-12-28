package awsservicecatalogappregistry


// Properties for CfnAttributeGroupPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_servicecatalogappregistry as servicecatalogappregistry } from '@aws-cdk/cfn-property-mixins';
//
//   declare const attributes: any;
//   const cfnAttributeGroupMixinProps: servicecatalogappregistry.CfnAttributeGroupMixinProps = {
//     attributes: attributes,
//     description: 'description',
//     name: 'name',
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalogappregistry-attributegroup.html
//
type CfnAttributeGroupMixinProps struct {
	// A nested object in a JSON or YAML template that supports arbitrary definitions.
	//
	// Represents the attributes in an attribute group that describes an application and its components.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalogappregistry-attributegroup.html#cfn-servicecatalogappregistry-attributegroup-attributes
	//
	Attributes interface{} `field:"optional" json:"attributes" yaml:"attributes"`
	// The description of the attribute group that the user provides.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalogappregistry-attributegroup.html#cfn-servicecatalogappregistry-attributegroup-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the attribute group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalogappregistry-attributegroup.html#cfn-servicecatalogappregistry-attributegroup-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Key-value pairs you can use to associate with the attribute group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalogappregistry-attributegroup.html#cfn-servicecatalogappregistry-attributegroup-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

