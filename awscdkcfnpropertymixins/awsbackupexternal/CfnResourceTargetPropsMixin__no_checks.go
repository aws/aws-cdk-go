//go:build no_runtime_type_checking

package awsbackupexternal

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnResourceTargetPropsMixin) validateApplyToParameters(construct constructs.IConstruct) error {
	return nil
}

func (c *jsiiProxy_CfnResourceTargetPropsMixin) validateSupportsParameters(construct constructs.IConstruct) error {
	return nil
}

func validateCfnResourceTargetPropsMixin_IsMixinParameters(x interface{}) error {
	return nil
}

func validateNewCfnResourceTargetPropsMixinParameters(props *CfnResourceTargetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) error {
	return nil
}

